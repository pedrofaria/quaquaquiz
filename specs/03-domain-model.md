# 03 — Modelo de domínio

> 🗄️ **APOSENTADO (2026-11-03).** Este documento descreve o domínio do draft (Postgres, `User`,
> `Participant` persistido, PIN de 6 dígitos). O domínio real está em
> [`19-quiz-lifecycle.md`](19-quiz-lifecycle.md) (estados do quiz) e
> [`20-player-flow.md`](20-player-flow.md) (participante, presença, placar).
> **Não implemente nada daqui.** Preservado só como histórico.


Entidades, invariantes e máquinas de estado. Nome de entidade = nome de tabela em `snake_case`
plural; ver [`04-data-model.md`](04-data-model.md) para o SQL.

## 1. Diagrama de entidades

```
User 1───* Quiz 1───* Question 1───* Choice
  │            │
  │            └──* AsyncLink ──* AsyncResponse
  │
  └──* Session 1───* Participant 1───* Answer ──> Question
          │
          └──* Answer
User 1───* Session (host)
```

## 2. Entidades

### 2.1 `User`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `email` | text | único, normalizado lowercase, validado |
| `passwordHash` | text | Argon2id, nunca sai do servidor |
| `displayName` | text | 2–60 |
| `role` | enum | `admin` \| `host` \| `player` |
| `isActive` | bool | desativar não apaga histórico |
| `createdAt`/`updatedAt` | timestamptz | UTC |

**Invariantes**
- `I-U1`: e-mail único globalmente (case-insensitive).
- `I-U2`: sempre deve existir ≥1 `admin` ativo (bloquear desativar o último).
- `I-U3`: `player` não pode acessar `/api/v1/quizzes` de outros hosts; só participa.

### 2.2 `Quiz`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `ownerId` | uuid | FK users, cascade delete |
| `title` | text | 3–120 |
| `description` | text? | ≤ 500 |
| `coverImageId` | uuid? | FK uploads |
| `defaultTimeLimitSec` | int | 5–120, default 20 |
| `settings` | jsonb | `{randomizeQuestions, randomizeChoices, showLeaderboard, allowLateJoin, speedScoring}` |
| `archivedAt` | timestamptz? | soft delete |
| `createdAt`/`updatedAt` | | |

**`settings` (defaults):** `{randomizeQuestions:false, randomizeChoices:true, showLeaderboard:true, allowLateJoin:false, speedScoring:true}`.
Validado por Zod (`quizSettingsSchema`), sem chaves extras (`.strict()`).

**Invariantes**
- `I-Q1`: todo quiz pertence a exatamente um `owner` com papel `host` ou `admin`.
- `I-Q2`: `archivedAt` != null ⇒ não pode iniciar sessão nova (sessões existentes seguem).
- `I-Q3`: quiz "publicável" ⇔ ≥1 pergunta, cada pergunta com enunciado, 2–6 alternativas,
  exatamente ≥1 correta (e `single_choice`/`true_false` com **exatamente** 1 correta),
  `timeLimitSec` e `points` dentro dos limites. `GET /quizzes/:id/validate` retorna os erros.

### 2.3 `Question`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `quizId` | uuid | FK quizzes, cascade |
| `position` | int | 0-based, único por quiz |
| `type` | enum | `single_choice` \| `multi_choice` \| `true_false` |
| `prompt` | text | 1–300 |
| `imageId` | uuid? | FK uploads |
| `explanation` | text? | ≤ 500 |
| `timeLimitSec` | int | 5–120 (herda default do quiz na criação) |
| `points` | int | 0–2000, default 1000 |

**Invariantes**
- `I-QN1`: `true_false` ⇒ exatamente 2 `Choice` com textos `Verdadeiro`/`Falso` e 1 correta.
- `I-QN2`: `single_choice`/`true_false` ⇒ exatamente 1 `Choice.isCorrect = true`.
- `I-QN3`: `multi_choice` ⇒ ≥2 corretas e ≥1 incorreta.
- `I-QN4`: `position` contígua a partir de 0; reordenação é transacional.
- `I-QN5`: `points = 0` significa "pergunta sem pontuação" (válida, ex.: enquete).

### 2.4 `Choice`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `questionId` | uuid | FK questions, cascade |
| `position` | int | 0-based, único por pergunta |
| `text` | text | 1–120 |
| `isCorrect` | bool | **nunca sair em payload público antes de `question_closed`** |

**Invariantes**
- `I-C1`: 2–6 alternativas por pergunta, `position` contígua.
- `I-C2`: textos não vazios; duplicatas na mesma pergunta são permitidas mas geram warning na UI.

### 2.5 `Session` (a "run": partida ao vivo OU aplicação assíncrona)

Uma única entidade para os dois modos, discriminada por `mode`. Motivo: relatório, CSV e autorização
iguais. ADR-0006.

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `quizId` | uuid | FK quizzes |
| `hostId` | uuid | FK users |
| `mode` | enum | `live` \| `async` |
| `status` | enum | ver máquina de estados |
| `pin` | text? | 6 dígitos, **só `live`**; único entre sessões `lobby`/`running` |
| `joinCode` | text? | 8 chars base32, **só `async`**; único |
| `currentQuestionIndex` | int | -1 no lobby |
| `startedAt`/`endedAt` | timestamptz? | |
| `expiresAt` | timestamptz? | só `async` |
| `maxResponses` | int? | só `async` |
| `settings` | jsonb | cópia **congelada** dos settings do quiz no início (snapshot) |
| `questionOrder` | uuid[] | ordem das perguntas sorteada no início (congelada) |
| `createdAt` | | |

**Invariantes**
- `I-S1`: `mode = live` ⇒ `pin != null` e `joinCode = null`; `mode = async` ⇒ o inverso.
- `I-S2`: `questionOrder` e `settings` são **snapshot**: editar o quiz depois não altera a sessão.
- `I-S3`: não é possível iniciar sessão com quiz não publicável (`I-Q3`).
- `I-S4`: PIN/código só são liberados/únicos enquanto a sessão está `lobby`/`running`
  (`async`: enquanto `running` e não expirada).

### 2.6 `Participant`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `sessionId` | uuid | FK sessions, cascade |
| `userId` | uuid? | se o jogador estava logado |
| `nickname` | text | 2–20, único por sessão (case-insensitive) |
| `avatarSeed` | text | 6 chars, gerado (cor/emoji determinístico) |
| `tokenHash` | text | hash do `participantToken` (reconexão); **nunca** o token em claro |
| `score` | int | cache do total (recalculável de `Answer.pointsAwarded`) |
| `streak` | int | acertos consecutivos atual |
| `kickedAt` | timestamptz? | host expulsou |
| `joinedAt`/`lastSeenAt` | timestamptz | |

**Invariantes**
- `I-P1`: apelido único na sessão (normalizado: trim + casefold).
- `I-P2`: no `mode = async`, apelido **não** precisa ser único (pessoas diferentes, mesmo nome) —
  unicidade só vale em `live`. Diferença intencional, ver ADR-0007.
- `I-P3`: `score` é sempre a soma de `Answer.pointsAwarded` daquele participante (teste de
  consistência obrigatório no relatório).
- `I-P4`: participante `kickedAt != null` não pode enviar respostas nem reconectar.

### 2.7 `Answer`

| Campo | Tipo | Regra |
|---|---|---|
| `id` | uuid v7 | PK |
| `sessionId` | uuid | FK, denormalizado para consulta |
| `participantId` | uuid | FK participants, cascade |
| `questionId` | uuid | FK questions |
| `choiceIds` | uuid[] | seleção enviada |
| `submittedAt` | timestamptz | relógio **do servidor** |
| `elapsedMs` | int | `submittedAt - questionStartedAt` |
| `isCorrect` | bool | calculado no servidor |
| `pointsAwarded` | int | calculado por `specs/07` |
| `streakAfter` | int | para auditoria |

**Invariantes**
- `I-A1`: **1 resposta por (participantId, questionId)** — unique constraint.
- `I-A2`: só aceita enquanto a pergunta está aberta e `elapsedMs <= timeLimit*1000 + grace(500)`.
- `I-A3`: `choiceIds` ⊆ alternativas da pergunta, sem duplicatas, não vazio.
- `I-A4`: `isCorrect`/`pointsAwarded` são derivados de `choiceIds` + `questionStartedAt`; recalculáveis
  e usados em auditoria/teste.

### 2.8 `AsyncLink` + `AsyncResponse`

Link público de aplicação assíncrona (`joinCode`), com `expiresAt`/`maxResponses`.
`AsyncResponse` é o "participante assíncrono": `{id, sessionId, nickname, email?, userId?, startedAt,
finishedAt, score, totalCorrect, totalQuestions}` e suas respostas em `Answer` (mesma tabela).

**Regra:** o participante assíncrono é criado como `Participant` (`userId` opcional) com `tokenHash`
do próprio navegador, mantendo `Answer` e relatórios unificados. Não criar tabela paralela.

### 2.9 `Upload`

`{id, ownerId, kind: image, mime, bytes, width?, height?, storageKey, createdAt}`.
`storageKey` é o nome aleatório no volume; URL pública `/uploads/<storageKey>.<ext>`.

### 2.10 `AuditLog`

`{id, actorUserId?, action, targetType, targetId, ipHash, meta jsonb, createdAt}` — ações sensíveis:
login falho/sucesso, criação/desativação de usuário, expulsão de participante, encerramento de sessão,
deleção de quiz.

## 3. Máquina de estados da sessão `live`

```
         create                 host_start
  [lobby] ─────────────► [lobby] ──────────► [question_open]
     ▲                     │                    │  │
     │                     │ host_end           │  │ tempo esgotado / host_close
     │                     ▼                    │  ▼
     │                 [cancelled]              │ [question_closed]
     │                                          │        │ host_next
     │                                          │        ├──► [question_open] (próx.)
     │                                          │        └──► [leaderboard] (fim do quiz)
     │                                          │                    │ host_end
     └──────────────────────────────────────────┴────────────► [finished]
```

| Estado | Quem pode chegar | Aceita resposta? | Evento WS emitido |
|---|---|---|---|
| `lobby` | criação | não | `session_state` |
| `question_open` | `host_start`, `host_next` | **sim** | `question_started` |
| `question_closed` | tempo esgotado, todos responderam, `host_close` | não | `question_closed`, `answer_stats`, `leaderboard_update` |
| `leaderboard` | último `question_closed` | não | `leaderboard_update` (top 10) |
| `finished` | `host_end` após última pergunta | não | `session_finished` |
| `cancelled` | `host_end` antes de começar | não | `session_cancelled` |

Transições inválidas retornam erro `409 CONFLICT` com `code: "INVALID_STATE_TRANSITION"`.

**Fechamento automático:** ocorre quando `now >= deadline` **ou** quando todos os participantes
ativos já responderam (fechamento antecipado). Fechar antecipadamente **não avança** a pergunta — só
o host avança com `host_next`. Verificado no ticker de 250 ms.

## 4. Máquina de estados da sessão `async`

```
[created] ─(primeira resposta)─► [running] ─(finishedAt do participante)─► [running]
[running] ─ expiresAt/maxResponses atingido ou host_end ─► [closed]
```

Participante assíncrono pode pausar e retomar pelo mesmo navegador (token local) enquanto
`running`; respostas já dadas não mudam.

## 5. Regras transversais

| Regra | Descrição |
|---|---|
| `domain:authorization` | `host` só acessa quiz/sessão de sua posse; `admin` acessa tudo; ver `specs/10` §4 |
| `domain:soft-delete` | Quiz arquivado (`archivedAt`) não aparece em listagens padrão e não inicia sessão |
| `domain:snapshot` | Sessão nunca muda retroativamente por edição do quiz |
| `domain:clock` | Todo tempo vem de `Clock.now()` injetável; nenhum `Date.now()` direto em `domain/`/`realtime/` |
| `domain:ids` | UUID v7 gerado no servidor via `infra/ids` (ordenável por tempo) |

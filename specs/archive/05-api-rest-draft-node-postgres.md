# 05 — Contrato REST

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


Base: `/api/v1`. JSON UTF-8. `Content-Type: application/json` (exceto upload `multipart/form-data`).
Especificação executável: [`openapi.yaml`](openapi.yaml). O servidor é validado contra ele nos testes.

## 1. Convenções

| Tema | Regra |
|---|---|
| IDs | UUID v7 string |
| Datas | ISO 8601 UTC (`2026-11-03T22:31:00.000Z`) |
| Nomes de campo | `camelCase` no JSON |
| Listagens | `{ items: [...], page: 1, pageSize: 20, total: 42 }`; `pageSize` máx 100 |
| Ordenação | `?sort=-updatedAt` (prefixo `-` = desc) |
| Filtros | query params explícitos, validados por Zod |
| Autenticação | cookie `qq_session` (httpOnly, Secure em prod, SameSite=Lax) |
| CSRF | rotas de escrita exigem header `x-qq-csrf` igual ao cookie `qq_csrf` (double-submit); `SameSite=Lax` como segunda barreira |
| Idempotência | `POST /sessions/:id/answers` é idempotente por `(participant, question)` — repetir retorna a resposta existente |
| Não vaza segredo | DTOs nunca incluem `passwordHash`, `tokenHash`, `isCorrect` (fora de `/play` pós-fechamento) |

## 2. Formato de erro (RFC 9457 `problem+json`)

```json
{
  "type": "https://quaquaquiz.dev/errors/validation-failed",
  "title": "Validation failed",
  "status": 422,
  "detail": "Uma ou mais campos são inválidos.",
  "code": "VALIDATION_FAILED",
  "requestId": "01JCM8...",
  "errors": [
    { "path": "questions[0].choices", "message": "Mínimo de 2 alternativas", "code": "too_small" }
  ]
}
```

`Content-Type: application/problem+json`. Códigos estáveis (`code`) — a UI depende deles, não das
mensagens:

| HTTP | `code` | Quando |
|---|---|---|
| 400 | `BAD_REQUEST` | corpo/query inválido de forma genérica |
| 401 | `UNAUTHENTICATED` | sem cookie válido |
| 403 | `FORBIDDEN` | autenticado sem permissão (não é dono) |
| 404 | `NOT_FOUND` | recurso inexistente ou invisível ao usuário |
| 409 | `INVALID_STATE_TRANSITION` | ação inválida para o estado atual |
| 409 | `NICKNAME_TAKEN` / `EMAIL_TAKEN` / `PIN_COLLISION` | conflito de unicidade |
| 410 | `SESSION_CLOSED` / `LINK_EXPIRED` | sessão encerrada/expirada |
| 413 | `PAYLOAD_TOO_LARGE` | upload > 2 MB |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | mime não permitido |
| 422 | `VALIDATION_FAILED` | Zod falhou (`errors[]` preenchido) |
| 429 | `RATE_LIMITED` | cabeçalho `Retry-After` presente |
| 500 | `INTERNAL` | inesperado (sem stack na resposta) |

## 3. Autenticação

### `POST /auth/register`
Cria conta. Em instância fechada (`ALLOW_REGISTER=false`, default em produção) exige estar logado
como `admin` e aceita `role`. Corpo: `{email, password, displayName, role?}`.
Resposta `201 {user}` + set-cookie. Erros: `409 EMAIL_TAKEN`, `403 FORBIDDEN` (registro fechado).

### `POST /auth/login`
`{email, password}` → `200 {user}` + cookies `qq_session`, `qq_csrf`.
Rate limit: 5 tentativas / 15 min por `ip+email`; resposta sempre `401 INVALID_CREDENTIALS`
(não revela se o e-mail existe).

### `POST /auth/logout` → `204`, revoga sessão.
### `GET /auth/me` → `200 {user}` | `401`.
### `POST /auth/password` — `{currentPassword, newPassword}` → `204`; revoga outras sessões.

Regra de senha: ≥ 10 caracteres, não pode estar na lista de top-1000 comuns
(`packages/shared/src/constants.ts: COMMON_PASSWORDS`), máx 200.

## 4. Quizzes (host/admin)

| Método | Rota | Descrição |
|---|---|---|
| GET | `/quizzes` | `?q=&archived=false&page=&pageSize=` — só do dono (admin: `?ownerId=`) |
| POST | `/quizzes` | `{title, description?, coverImageId?, defaultTimeLimitSec?, settings?}` → `201` |
| GET | `/quizzes/:id` | quiz + perguntas + alternativas (**visão do dono: inclui `isCorrect`**) |
| PATCH | `/quizzes/:id` | parcial |
| DELETE | `/quizzes/:id` | arquiva (`archivedAt`) → `204`. `?hard=true` (admin) apaga |
| POST | `/quizzes/:id/duplicate` | `201` nova cópia (título + " (cópia)") |
| GET | `/quizzes/:id/validate` | `{publishable: boolean, errors: [{questionId?, path, message}]}` |
| POST | `/quizzes/:id/questions` | cria pergunta + alternativas em uma chamada (transacional) |
| PATCH | `/questions/:id` | atualiza prompt/imagem/tempo/pontos |
| PUT | `/questions/:id/choices` | substitui o conjunto de alternativas (transacional, preserva ids quando possível) |
| DELETE | `/questions/:id` | remove e reindexa `position` |
| PUT | `/quizzes/:id/questions/order` | `{questionIds: [uuid,...]}` reordena (transacional, DEFERRABLE) |

**Payload de criação de pergunta:**
```json
{
  "type": "single_choice",
  "prompt": "Qual é a capital da Austrália?",
  "imageId": null,
  "explanation": "Sydney é a maior cidade, mas a capital é Camberra.",
  "timeLimitSec": 20,
  "points": 1000,
  "choices": [
    { "text": "Sydney",    "isCorrect": false },
    { "text": "Camberra",  "isCorrect": true  },
    { "text": "Melbourne", "isCorrect": false },
    { "text": "Perth",     "isCorrect": false }
  ]
}
```
Validação aplica `I-QN1..I-QN5` (`specs/03`) e retorna `422` com `errors[]` apontando o índice.

## 5. Sessões ao vivo

| Método | Rota | Descrição |
|---|---|---|
| POST | `/sessions` | `{quizId, mode:"live"}` → `201 {id, pin, status:"lobby", settings, questionCount}` |
| POST | `/sessions/async` | `{quizId, expiresAt?, maxResponses?}` → `201 {id, joinCode, url}` |
| GET | `/sessions` | histórico do host: `?mode=&status=&page=` |
| GET | `/sessions/:id` | estado atual (host ou admin) |
| POST | `/sessions/:id/start` | lobby → primeira pergunta (`question_open`) |
| POST | `/sessions/:id/close-question` | fecha a pergunta atual manualmente |
| POST | `/sessions/:id/next` | `question_closed|leaderboard` → próxima pergunta ou `leaderboard` final |
| POST | `/sessions/:id/end` | encerra (`finished`/`cancelled`) |
| POST | `/sessions/:id/restart` | reabre sessão do mesmo quiz como nova `live` (**gera novo PIN**) |
| POST | `/sessions/:id/participants/:pid/kick` | expulsa participante → `204` |

> Não existe rota `DELETE` para expulsar: use sempre o `POST .../kick` acima.

## 6. Entrada do jogador (público, sem login)

| Método | Rota | Descrição |
|---|---|---|
| GET | `/play/:pin` | metadados públicos da sala: `{sessionId, quizTitle, hostName, status, participantCount, settings:{showLeaderboard}, canJoin}` |
| POST | `/play/:pin/join` | `{nickname, participantToken?}` → `200 {participantId, participantToken, sessionId, status, rejoin:boolean}` |
| GET | `/play/:sessionId/me` | estado do participante (via `x-participant-token`) |
| POST | `/play/:sessionId/answers` | **fallback HTTP** de resposta (o caminho normal é WS) |

Regras:
- `join` com `participantToken` válido ⇒ reconexão (`rejoin: true`), mantém score.
- `join` em `status != lobby` ⇒ `409 JOIN_CLOSED` (a menos que `settings.allowLateJoin`).
- `join` com apelido repetido em `live` ⇒ `409 NICKNAME_TAKEN`.
- Rate limit: 10 joins/min por IP; 20/min por PIN.
- `participantToken`: 32 bytes base64url aleatório; guardado **hasheado**; devolvido uma única vez.

## 7. Assíncrono (público)

| Método | Rota | Descrição |
|---|---|---|
| GET | `/a/:code` | metadados: `{title, questionCount, timeLimitTotalSec, expiresAt, accepting}` |
| POST | `/a/:code/start` | `{nickname, email?}` → `201 {participantId, participantToken, questions[]}` (**sem gabarito**) |
| POST | `/a/:code/answers` | `{questionId, choiceIds}` → `200 {accepted, answeredCount, totalQuestions}` |
| POST | `/a/:code/finish` | → `200 {score, totalCorrect, totalQuestions, totalTimeMs, review[]}` (review inclui gabarito **depois** de finalizar) |

Idempotente: repetir `POST /answers` da mesma pergunta retorna `200 {accepted:false, reason:"ALREADY_ANSWERED", previous}`.

## 8. Relatórios

| Método | Rota | Descrição |
|---|---|---|
| GET | `/sessions/:id/results` | ranking completo + stats por pergunta |
| GET | `/sessions/:id/export.csv` | `text/csv; charset=utf-8`, `Content-Disposition: attachment` |

**`/results`** (shape):
```json
{
  "session": { "id":"…","mode":"live","status":"finished","quizTitle":"…","startedAt":"…","endedAt":"…" },
  "summary": { "participants": 27, "questions": 5, "avgScore": 3120, "avgCorrectRate": 0.61 },
  "ranking": [
    { "rank":1,"participantId":"…","nickname":"Ana","score":4820,"correct":5,"totalElapsedMs":18230,"avatarSeed":"a1b2c3" }
  ],
  "questions": [
    { "questionId":"…","position":0,"prompt":"…","type":"single_choice","correctRate":0.74,
      "answered":27,"avgElapsedMs":8123,
      "choices":[ {"choiceId":"…","text":"…","isCorrect":false,"selected":7} ] }
  ]
}
```
`choices` só em `finished`/`closed` — relatório de sessão ativa retorna `403 SESSION_NOT_FINISHED`.

**CSV**: separador `;` + BOM UTF-8 (compatível com Excel pt-BR). Colunas:
`participante;pontuacao;acertos;tempo_total_ms;posicao;<pergunta_1>;...;<pergunta_n>`
Célula de pergunta = `ACERTO` | `ERRO` | `` (não respondeu) | pontos? Não: apenas acerto/erro.
Cabeçalho de pergunta = `Q1: <prompt truncado 60>`.

## 9. Admin

| Método | Rota | Descrição |
|---|---|---|
| GET | `/admin/users` | `?role=&q=&page=` |
| POST | `/admin/users` | cria host (mesmo de `/auth/register` com `role`) |
| PATCH | `/admin/users/:id` | `{role?, isActive?}` — bloqueia desativar o último admin |
| GET | `/admin/sessions` | todas as sessões |
| GET/PATCH | `/admin/settings` | `{instanceName, logoUrl?, allowRegister}` |

## 10. Uploads

`POST /uploads/images` — `multipart/form-data` campo `file`. Regras (`specs/10` §7):
- mime declarado ∈ `image/png|jpeg|webp`; **valide por magic bytes**, não pelo header.
- ≤ 2 MB; dimensão máx 4096×4096 (leia com `sharp` no servidor).
- Re-encode com `sharp` (strip EXIF) → salva WebP qualidade 82 + PNG original descartado.
- Nome: `crypto.randomUUID()` + `.webp`; grava em `/data/uploads`.
- `201 {id, url:"/uploads/<key>.webp", width, height, bytes}`.

## 11. Health

`GET /health` (sem auth, sem rate limit):
```json
{ "status":"ok", "db":"up", "version":"1.0.0", "uptimeSec":1234 }
```
`503` com `{"status":"degraded","db":"down"}` se o banco não responde em 1000 ms.

## 12. Rate limits (valores canônicos)

| Rota | Limite | Chave |
|---|---|---|
| `POST /auth/login` | 5 / 15 min | ip + email |
| `POST /auth/register` | 5 / hora | ip |
| `POST /play/:pin/join` | 10 / min | ip |
| `GET /play/:pin` | 60 / min | ip |
| `POST /play/*/answers` (HTTP) | 30 / min | participantToken |
| `POST /a/:code/start` | 10 / min | ip |
| `POST /uploads/images` | 20 / hora | userId |
| demais | 300 / min | ip |

Ao exceder: `429` + `Retry-After` + `code: RATE_LIMITED`.

## 13. Paginação e performance

- `page` 1-based; `pageSize` default 20, máx 100.
- `total` vem de `COUNT(*)` na mesma transação da página (aceitável na escala do MVP).
- Sempre `LIMIT` explícito; proibido listar sem paginação.

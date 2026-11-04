# 06 — Protocolo de tempo real (WebSocket)

> 🗄️ **APOSENTADO (2026-11-03).** O protocolo real (envelope `{v,type,ts,data}`,
> `hello/hello_ok`, `question`, `answer`, `reveal`, `leaderboard`, `finished`) está em
> [`05-api-rest.md`](05-api-rest.md) §7, com o comportamento em
> [`20-player-flow.md`](20-player-flow.md). O handshake com `participantToken` e o limite de 200
> jogadores **não existem** no produto. **Não implemente nada daqui.**


Endpoint: `GET /ws` (upgrade). Transporte: **WS puro**, JSON texto, uma mensagem por frame.
Versão do protocolo: `1`. Toda mensagem tem o envelope:

```json
{ "v": 1, "type": "<evento>", "ts": 1762294260000, "data": { } }
```

- `ts` = milissegundos epoch **do servidor** (nos eventos do servidor) / do cliente (nos do cliente,
  usado apenas para diagnóstico — o servidor ignora).
- `data` é específico do `type`. Tipos desconhecidos são **ignorados** (forward compatibility), com
  log em nível `debug`.
- Mensagem inválida (não-JSON, sem `type`, > 64 KB) ⇒ `error {code:"BAD_FRAME"}` + fecha o socket.

## 1. Handshake

O primeiro frame do cliente **deve** ser `hello`, em até **10 s**, senão o servidor fecha com code
`4001`. Antes do `hello`, nenhuma outra mensagem é aceita.

### Cliente → servidor: `hello`

```jsonc
// host (usa cookie de sessão httpOnly; nada de token no frame)
{ "v":1, "type":"hello", "ts":0, "data": { "role":"host", "sessionId":"<uuid>" } }

// jogador (token opaco recebido de POST /play/:pin/join)
{ "v":1, "type":"hello", "ts":0, "data": { "role":"player", "sessionId":"<uuid>", "participantToken":"<32 bytes base64url>" } }

// jogador entrando direto pelo PIN (servidor resolve a sessão)
{ "v":1, "type":"hello", "ts":0, "data": { "role":"player", "pin":"482913", "participantToken":"…" } }
```

### Servidor → cliente: `hello_ok`

```json
{ "v":1, "type":"hello_ok", "ts":1762294260000,
  "data": {
    "sessionId":"…", "role":"host",
    "serverTime":1762294260000,
    "protocol":1,
    "state": { /* objeto SessionState — ver §3 */ }
  } }
```

Erros de handshake: `error {code:"UNAUTHORIZED"}` (token inválido), `"SESSION_NOT_FOUND"`,
`"SESSION_CLOSED"`, `"KICKED"`, `"ROOM_FULL"` (> 200 participantes). Após erro, o servidor fecha com
code `4003`.

## 2. Eventos servidor → cliente

Todos os payloads de pergunta passam por `sanitize.ts`, que **remove `isCorrect` de todas as
alternativas**. Teste obrigatório: nenhuma mensagem antes de `question_closed` contém a string
`isCorrect` nem `correctChoiceIds`.

| `type` | `data` | Quando |
|---|---|---|
| `session_state` | `SessionState` | no `hello_ok`, em mudança de estado, e após reconexão |
| `participant_joined` | `{participantId, nickname, avatarSeed, count}` | jogador entra |
| `participant_left` | `{participantId, nickname, count, kicked:boolean}` | sai/expulsa |
| `question_started` | `{index, total, question:{id,prompt,imageUrl,type,timeLimitSec,points,choices:[{id,text,position}]}, startedAt, endsAt}` | host inicia pergunta |
| `question_closed` | `{index, correctChoiceIds:[...], counts:{[choiceId]:number}, answered, participants, explanation?:string}` | fecha (tempo, todos, host) |
| `answer_stats` | `{index, counts, answered, participants}` | progresso parcial (host: a cada 1 s; jogador: agregado a cada 2 s) |
| `answer_accepted` | `{questionId, choiceIds, elapsedMs}` | confirmação da resposta do jogador |
| `answer_rejected` | `{questionId, reason}` — `LATE` \| `ALREADY_ANSWERED` \| `CLOSED` \| `INVALID` | resposta recusada |
| `leaderboard_update` | `{index, top:[{rank,nickname,score,streak,avatarSeed}], me?:{rank,score}}` | após fechar pergunta (se `settings.showLeaderboard`) |
| `session_finished` | `{ranking:[…], summary:{participants,questions,avgScore}, podium:[3]}` | host encerra |
| `session_cancelled` | `{reason}` | host cancela no lobby |
| `pong` | `{serverTime}` | resposta a `ping` |
| `error` | `{code, message, requestId?}` | erro pontual (não fecha o socket) |

`answer_stats` para jogador é **agregado sem identificação** (só contagem por alternativa) — nunca
revele quem escolheu o quê durante a pergunta.

### `SessionState`

```ts
type SessionState = {
  sessionId: string;
  status: 'lobby'|'question_open'|'question_closed'|'leaderboard'|'finished'|'cancelled';
  mode: 'live'|'async';
  quizTitle: string;
  hostName: string;
  index: number;                    // -1 no lobby
  totalQuestions: number;
  participantCount: number;
  settings: { showLeaderboard: boolean; randomizeChoices: boolean; speedScoring: boolean };
  question?: {                      // presente em question_open/question_closed (sanitizado)
    id: string; prompt: string; imageUrl?: string; type: QuestionType;
    timeLimitSec: number; points: number;
    choices: { id: string; text: string; position: number }[];
  };
  startedAt?: number;               // epoch ms
  endsAt?: number;                  // epoch ms (question_open)
  me?: { participantId: string; nickname: string; score: number; streak: number; answeredCurrent: boolean };
};
```

## 3. Eventos cliente → servidor

| `type` | `data` | Autorização | Efeito |
|---|---|---|---|
| `hello` | ver §1 | — | handshake |
| `answer` | `{questionId, choiceIds:[uuid]}` | player da sessão | registra resposta |
| `host_start` | `{}` | host da sessão | `lobby` → `question_open` (índice 0) |
| `host_close` | `{}` | host | `question_open` → `question_closed` |
| `host_next` | `{}` | host | próxima pergunta ou `leaderboard` |
| `host_end` | `{}` | host | encerra |
| `host_kick` | `{participantId}` | host | expulsa |
| `ping` | `{}` | qualquer | responde `pong` |

Regras de autorização (nunca confie no `role` declarado — revalide no servidor):

- `role:"host"` ⇒ a sessão de login do cookie precisa ser do `hostId` da sessão (ou `admin`).
- `role:"player"` ⇒ o `participantToken` (hasheado) precisa bater com `participants.token_hash` da
  sessão e `kicked_at IS NULL`.
- Ação de host recebida de socket de jogador ⇒ `error {code:"FORBIDDEN"}` + log `warn` (tentativa de
  abuso é auditada em `audit_log`, action `ws.forbidden_action`).

## 4. Regra crítica: não vazar gabarito

| Momento | Pode conter `isCorrect`/`correctChoiceIds`? |
|---|---|
| `/quizzes/:id` (dono) | sim |
| `question_started`, `session_state` em `question_open` | **NÃO** |
| `answer_stats` durante a pergunta | **NÃO** |
| `question_closed` e posterior | sim |
| `/a/:code/start` (assíncrono) | **NÃO** |
| `/a/:code/finish` | sim (review) |

Implementação: `sanitizeQuestion(question)` remove o campo (não apenas `false`) e
`sanitizeChoice` retorna `{id,text,position}`. Teste de integração varre **todo** frame emitido
durante uma partida e falha se encontrar `isCorrect`. Ver `specs/11` §4 (T-SEC-3).

## 5. Autoridade de tempo

- O servidor guarda `questionStartedAt` (epoch ms) e `deadline = startedAt + timeLimitMs`.
- O cliente calcula `offset = serverTime - Date.now()` no `hello` e corrige a cada `pong` (a cada
  15 s) com média móvel exponencial: `offset = 0.8*offset + 0.2*(serverTime - now)`.
- O progresso visual usa `endsAt - (Date.now() + offset)`.
- **`elapsedMs` gravado é sempre `serverNow - questionStartedAt`** no instante em que o servidor
  recebe a resposta. O cliente nunca envia tempo.
- Grace de **500 ms** após `deadline` (`I-A2`) para absorver latência de rede; depois disso,
  `answer_rejected {reason:"LATE"}`.

## 6. Reconexão e resiliência

- Cliente: backoff exponencial com jitter — 0.5 s, 1 s, 2 s, 4 s, 8 s (máx), infinito enquanto a
  aba estiver visível; pausa quando `document.hidden`.
- No reconnect, o cliente repete o `hello` com o mesmo `participantToken`; o servidor responde
  `hello_ok` com o `state` completo (inclui `me.answeredCurrent`).
- Se a pergunta ainda está aberta e o jogador **não** respondeu, ele pode responder com o tempo
  correndo desde o `startedAt` original (sem reset, sem bônus por "voltar").
- Se o jogador já respondeu, o servidor devolve `answer_accepted` idempotente.
- Sockets "zumbis": `ping` a cada 15 s, `pong` esperado em 10 s; sem `pong` por 45 s ⇒
  `socket.terminate()`, `participant_left {kicked:false}` (apenas se não houver outro socket vivo do
  mesmo participante — abas múltiplas contam como um).
- Múltiplas abas do mesmo jogador: permitido; ambas recebem eventos; responder em uma marca
  `answeredCurrent` nas duas.

## 7. Ordem e consistência

- Toda emissão para uma sala passa por `hub.broadcast(sessionId, message)` → `room.sequence++`
  anexado em `data._seq` (aditivo, opcional no cliente). Cliente descarta `_seq` menor que o último
  visto na mesma conexão (protege contra frames fora de ordem em reconexão).
- Eventos de estado (`question_started`, `question_closed`) são emitidos **após** o commit no banco.
  Se o commit falhar, o servidor reverte a transição e emite `error {code:"PERSISTENCE_FAILED"}`.

## 8. Limites

| Item | Valor |
|---|---|
| Tamanho máximo de frame | 64 KB |
| Participantes por sala | 200 |
| Sockets por participante | 5 (acima: fecha o mais antigo) |
| Frequência de `answer` | 1 por pergunta por participante (extras ⇒ `answer_rejected ALREADY_ANSWERED`) |
| Broadcast de `answer_stats` (host) | no máx 1/s por sala |
| Conexões WS por IP | 20 |

## 9. Testes do protocolo (obrigatórios)

| ID | Teste |
|---|---|
| T-WS-1 | `hello` sem autenticar em 10 s ⇒ fecha `4001` |
| T-WS-2 | jogador tentando `host_start` ⇒ `error FORBIDDEN` e estado não muda |
| T-WS-3 | nenhum frame pré-`question_closed` contém `isCorrect` (varredura) |
| T-WS-4 | resposta após `deadline + grace` ⇒ `answer_rejected LATE` |
| T-WS-5 | reconexão com token válido devolve score e `answeredCurrent` corretos |
| T-WS-6 | 200 clientes simultâneos recebem `question_started` em < 250 ms p95 (teste de carga) |
| T-WS-7 | expulsar participante emite `participant_left {kicked:true}` e bloqueia novo `hello` |
| T-WS-8 | frame > 64 KB ⇒ `BAD_FRAME` + close |

# 05 — Superfície HTTP (v0)

> Substitui o draft (REST com contas/admin/relatórios), preservado em
> `specs/archive/05-api-rest-draft-node-postgres.md`. A superfície aqui é **mínima**: o produto é uma
> SPA embutida + um punhado de rotas JSON + um WebSocket.

## 1. Formas de rota

```
GET  /                          SPA (página de entrada por código)
GET  /q/{id}                    SPA (tela do jogador)
GET  /admin                     SPA (painel; exige ?token= na URL)
GET  /assets/*                  arquivos estáticos do build (cache longo)
GET  /healthz                   saúde do processo

GET  /api/q/{id}                meta pública do quiz
POST /api/q/{id}/join           entra na partida (cria participante + cookie)
GET  /ws                        WebSocket (ver `06`… substituído: ver §7)

GET  /api/admin/quizzes                  lista (id, nome, estado, erro)
POST /api/admin/quizzes                  cria quiz novo
GET  /api/admin/quizzes/{id}             quiz completo (com gabarito)
PUT  /api/admin/quizzes/{id}             grava o quiz (grava o .qqq.yaml)
POST /api/admin/quizzes/{id}/enable      habilita (loaded → enabled)
POST /api/admin/quizzes/{id}/disable     desabilita (enabled → loaded)
POST /api/admin/quizzes/{id}/start       inicia (enabled → running)
POST /api/admin/quizzes/{id}/stop        finaliza (running → finished, grava resultado)
GET  /api/admin/quizzes/{id}/participants       conectados + estado
POST /api/admin/quizzes/{id}/participants/{participantId}/kick
POST /api/admin/quizzes/{id}/participants/{participantId}/ban
GET  /api/admin/quizzes/{id}/results    prévia/placar (memória)
POST /api/admin/import                  upload de `.qqq.yaml`
```

Fallback SPA: qualquer `GET` que não comece com `/api`, `/ws`, `/assets` ou `/healthz` devolve
`index.html` (para recarregar `/q/1234` no celular funcionar).

## 2. Autenticação

| Área | Regra |
|---|---|
| Jogador (`/api/q/*`) | **pública**. A identidade vem do cookie `qq_participant` (httpOnly, `SameSite=Lax`, `Path=/`) criado no `join` |
| Painel (`/api/admin/*`) | **token de boot**: aceito em `?token=` **ou** header `X-QQ-Token`. Sem token válido ⇒ `403` |
| SPA do painel | `/admin?token=…` — o front lê o token da URL, guarda em `sessionStorage` e manda no header (V-04) |
| Comparação do token | constant-time (`subtle.ConstantTimeCompare`), nunca `==` |

Não há usuário, senha, sessão de login, CSRF token nem CORS: **mesma origem sempre**. Requisições com
`Origin` de outro host são rejeitadas em rotas de escrita (`403 WRONG_ORIGIN`).

## 3. Formato de erro (RFC 9457)

`Content-Type: application/problem+json`

```json
{ "type":"about:blank", "title":"Não encontrado", "status":404,
  "code":"QUIZ_NOT_FOUND", "detail":"Não encontramos um quiz com esse código.",
  "requestId":"01JCM8..." }
```

Códigos **estáveis** (a UI depende do `code`, não da mensagem):

| HTTP | `code` | Quando |
|---|---|---|
| 400 | `BAD_REQUEST` | JSON malformado |
| 403 | `FORBIDDEN` / `WRONG_ORIGIN` | token ausente/errado; origem estranha |
| 404 | `QUIZ_NOT_FOUND` | id inexistente **ou** quiz não habilitado (**mesma resposta**, D-33/D-15) |
| 409 | `INVALID_STATE` | ação inválida para o estado (`start` em `loaded`, editar em `running`…) |
| 409 | `NO_PLAYERS` | `start` sem nenhum jogador conectado |
| 413 / 415 | `TOO_LARGE` / `UNSUPPORTED_MEDIA_TYPE` | import > 1 MB ou não-`.yaml` |
| 422 | `YAML_INVALID` | arquivo não parseia ou falha validação (`errors[]`) |
| 429 | `RATE_LIMITED` | limite de `join` por IP |
| 500 | `INTERNAL` | inesperado (sem stack na resposta) |

`422 YAML_INVALID` traz `errors[]`:
```json
{ "code":"YAML_INVALID", "errors":[
  {"path":"questions[2].correct","message":"fora do intervalo (0..3)"},
  {"path":"config.questionTime","message":"duração inválida"} ] }
```

## 4. Jogador

### `GET /api/q/{id}`
Público. `{ "id":4821, "name":"Capitais do mundo", "questionCount":3, "state":"enabled" }`.
Se `state` não for `enabled`/`running` ⇒ `404 QUIZ_NOT_FOUND` (não confirma existência).

### `POST /api/q/{id}/join`
```jsonc
{ "name": "Ana" }                       // 2–20 chars após trim
```
`200 { "participantId":"…", "quizId":4821, "name":"Ana", "state":"enabled" }` + `Set-Cookie: qq_participant`.
- Nome normalizado (trim + colapso de espaços); duplicado permitido (V-08).
- `allowLateJoin:false` e `state:"running"` ⇒ `409 INVALID_STATE` (jogador entra só na próxima pergunta
  quando permitido — C-35).
- Rate limit: 10 `join`/min por IP.
- Repetir com cookie válido devolve o **mesmo** participante (D-46/D-47).

## 5. Admin — quizzes

### `GET /api/admin/quizzes`
```json
{ "items": [
  { "id":4821, "name":"Capitais do mundo", "file":"capitais.qqq.yaml", "questionCount":3,
    "state":"loaded", "error":null },
  { "id":7302, "name":null, "file":"quebrado.qqq.yaml", "questionCount":0,
    "state":"loaded", "error":"questions[0].choices: mínimo de 2" } ] }
```

### `GET /api/admin/quizzes/{id}`
Quiz completo **com gabarito** (é a visão do painel — nunca exposta ao jogador).

### `PUT /api/admin/quizzes/{id}`
Corpo = o quiz inteiro (mesmo shape de `18` §2). Grava `<nome>.qqq.yaml` (backup `.bak`, V-17) e
devolve o quiz relido do disco. Só permitido em `loaded` (V-16).

### `POST /api/admin/quizzes`
`{ "name": "Meu quiz" }` → cria o arquivo com **uma pergunta em branco** (P-26) e devolve o quiz.

### `POST /api/admin/import`
`multipart/form-data` campo `file` (`*.yaml`/`*.qqq.yaml`, ≤ 1 MB). Valida **antes** de gravar;
nunca sobrescreve arquivo existente (nesse caso `409 INVALID_STATE` com `detail` sugerindo renomear).

## 6. Admin — partida

| Rota | Efeito | Erros |
|---|---|---|
| `POST …/{id}/enable` | `loaded → enabled` (jogadores podem entrar) | `409 INVALID_STATE` se não estiver `loaded` |
| `POST …/{id}/disable` | `enabled → loaded` | `409` se `running` |
| `POST …/{id}/start` | `enabled → running` | `409 NO_PLAYERS` se 0 conectados |
| `POST …/{id}/stop` | `running → finished` **+ grava o resultado** | `200` com `{"resultFile":"results/…md"}` |
| `GET …/{id}/participants` | `{ "items":[{"id","name","connected","state","score"}] }` | — |
| `POST …/{id}/participants/{participantId}/kick` | desconecta | `404` |
| `POST …/{id}/participants/{participantId}/ban` | desconecta + impede reentrada neste quiz (V-03) | `404` |
| `GET …/{id}/results` | placar ao vivo (top + todos) | — |

`stop` é **idempotente** (D-42): chamar duas vezes devolve o mesmo `resultFile`, sem sobrescrever.
Se a gravação falhar ⇒ `500 RESULT_WRITE_FAILED` e o quiz **permanece** `running` (D-32).

## 7. Tempo real

O WebSocket em `/ws` é especificado no **doc do jogador** ([`20`](20-player-flow.md) §3–§4) e no
contrato de eventos abaixo; o protocolo antigo (handshake com `participantToken`, 200 jogadores,
`PIN`) está **superado**.

### Envelope
```json
{ "v":1, "type":"<evento>", "ts":1729000000000, "data": { } }
```
`ts` em ms epoch **do servidor**. Mensagem > 64 KB ou não-JSON ⇒ `error` + fecha o socket.

### Cliente → servidor
| type | data | quem |
|---|---|---|
| `hello` | `{}` | todos (a identidade vem do cookie); responde `hello_ok` com o estado |
| `answer` | `{ "choice": 2 }` | jogador (índice **na ordem exibida**); repetir = trocar (D-53) |
| `ping` | `{}` | todos |

### Servidor → cliente
| type | data | quando |
|---|---|---|
| `hello_ok` | `{state, participant?, quiz:{id,name,state}, serverTime, endsAt?}` | handshake / reconexão |
| `lobby` | `{participants:[{id,name}]}` | mudança na lista (ordem de chegada) |
| `question` | `{index, total, prompt, choices:[{index,text}], endsAt}` | pergunta aberta — **sem gabarito** |
| `answer_accepted` | `{choice, changed:boolean}` | confirmação (ou troca) |
| `answer_locked` | `{}` | quando `lockOnFirstTap` travou |
| `reveal` | `{index, correct, counts:[n,…], points?, myChoice?}` | pergunta fechada |
| `leaderboard` | `{top:[{name,score}], me:{rank,score}?}` | só se `showLeaderboard` (D-57) |
| `finished` | `{ranking:[{rank,name,score,state}], me?}` | fim da partida |
| `timeout` | `{index}` | jogador não respondeu (P-63) |
| `error` | `{code, message}` | erro pontual (não fecha) |

**Regra inviolável:** nenhum frame antes de `reveal` contém a alternativa correta (teste `T-SEC-1`).

## 8. Estáticos e cache

| Caminho | Cache |
|---|---|
| `/assets/*` (hash no nome do Vite) | `public, max-age=31536000, immutable` |
| `index.html` | `no-cache` |
| `/api/*`, `/ws` | `no-store` |

Cabeçalhos em todas as respostas: `X-Content-Type-Options: nosniff`,
`Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, e
CSP `default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; connect-src 'self' ws: wss:`.

## 9. Limites

| Item | Valor |
|---|---|
| Jogadores por quiz | 100 (alvo de teste; sem limite duro no código) |
| Nome do jogador | 2–20 chars |
| Import | 1 MB |
| Sessão de quiz simultânea | várias (C-27) |
| Rate limit de `join` | 10/min por IP |

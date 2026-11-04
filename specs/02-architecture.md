# 02 — Arquitetura técnica

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


## 1. Forma geral

Aplicação **web single-tenant** distribuída como **uma imagem Docker** que expõe uma única porta
(3000) servindo três coisas no mesmo processo Node:

```
┌──────────────────────────────────────────────────────────────┐
│ Container quaquaquiz (Node 22, 1 processo)                   │
│                                                              │
│  Fastify 5 (:3000)                                           │
│   ├── /api/v1/*        REST JSON                              │
│   ├── /ws              WebSocket (tempo real das salas)       │
│   ├── /uploads/*       imagens enviadas (disco)               │
│   ├── /health          liveness/readiness                     │
│   └── /*               SPA React (fallback index.html)        │
└──────────────┬───────────────────────────────────────────────┘
               │ SQL (postgres-js + Drizzle)
        ┌──────▼──────┐        ┌──────────────┐
        │ PostgreSQL 16│        │ volume /data │ (uploads)
        └──────────────┘        └──────────────┘
```

**Decisões estruturais (ver ADR):**
- **Um processo só** (HTTP + WS + SPA). Motivo: single-tenant, baixo custo operacional, WS sem
  sticky-session. ADR-0003.
- **Estado de sala em memória** do processo, com o banco como registro durável de respostas e
  resultado final. Motivo: latência e simplicidade; escala horizontal está fora do MVP. ADR-0004.
- **Sem Redis, sem fila, sem cron separado** no MVP. Um único ticker interno fecha perguntas.
- **Postgres obrigatório** (não SQLite): concorrência de 200 jogadores gravando respostas, JSONB e
  `EXPLAIN` decente. ADR-0002.

## 2. Stack travada (versões mínimas aceitáveis)

| Camada | Escolha | Versão |
|---|---|---|
| Runtime | Node.js LTS | 22.x |
| Package manager | pnpm workspaces | 9.x |
| Linguagem | TypeScript `strict: true` | 5.7+ |
| Backend HTTP | Fastify | 5.x |
| Validação/contrato | Zod + `fastify-type-provider-zod` | 3.23+ |
| WebSocket | `@fastify/websocket` (sobre `ws`) | 11.x |
| ORM | Drizzle ORM + `drizzle-kit` | 0.3x |
| Driver SQL | `postgres` (postgres-js) | 3.x |
| Banco | PostgreSQL | 16 |
| Hash de senha | `@node-rs/argon2` (Argon2id) | 2.x |
| Frontend | React + Vite | 19.x / 6.x |
| Roteamento | TanStack Router (file-based) | 1.x |
| Estado servidor | TanStack Query | 5.x |
| Estilo | Tailwind CSS + shadcn/ui (Radix) | 4.x |
| Gráficos | Recharts (só relatório) | 2.x |
| Testes | Vitest + Testing Library; Playwright | 3.x / 1.4x |
| Lint/format | ESLint flat config + Prettier | 9.x / 3.x |
| Logs | pino (`fastify` já traz) | — |

**Proibido sem ADR:** ORM alternativo, framework de UI alternativo, biblioteca de estado global
(Redux/MobX), `axios` (use `fetch`), moment/date-fns-tz (use `Intl` + `Temporal`-like helpers
próprios), qualquer coisa com postinstall binário.

## 3. Monorepo — layout detalhado

```
apps/server/src/
├── main.ts                 # bootstrap: build config → build server → listen
├── app.ts                  # monta plugins e rotas (testável sem listen)
├── config.ts               # parse de env com Zod (falha rápido)
├── http/
│   ├── plugins/            # auth, error-handler, rate-limit, static, security-headers
│   ├── routes/
│   │   ├── auth.ts  quizzes.ts  questions.ts  sessions.ts
│   │   ├── join.ts   async.ts   uploads.ts  reports.ts  admin.ts  health.ts
│   └── serializers.ts      # DTOs de saída (nunca vaze entidade crua)
├── realtime/
│   ├── hub.ts              # registro de salas em memória + broadcast
│   ├── room.ts             # máquina de estados de uma sala
│   ├── clock.ts            # abstração de tempo (injetável → testes com fake timers)
│   ├── protocol.ts         # handlers das mensagens client→server
│   ├── sanitize.ts         # remove gabarito de payloads de pergunta
│   └── socket.ts           # plugin @fastify/websocket, handshake, heartbeat
├── domain/
│   ├── scoring.ts          # reexporta de @qq/shared (fonte única)
│   ├── quiz-validation.ts  # "quiz publicável"
│   └── pin.ts              # geração/colisão de PIN
└── infra/
    ├── db.ts  migrations.ts  storage.ts  password.ts  ids.ts  logger.ts

apps/web/src/
├── main.tsx  router.tsx
├── routes/                 # TanStack Router file-based
│   ├── __root.tsx
│   ├── index.tsx                     # landing/login
│   ├── login.tsx  register.tsx
│   ├── app/                          # área do host (protegida)
│   │   ├── dashboard.tsx  quizzes.tsx  quizzes.$id.edit.tsx
│   │   ├── sessions.tsx   sessions.$id.results.tsx
│   │   └── admin.users.tsx
│   ├── play.$pin.tsx                 # entrada do jogador
│   ├── play.$pin.lobby.tsx  play.$pin.game.tsx  play.$pin.result.tsx
│   ├── host.$sessionId.tsx           # tela do host (projetor)
│   └── a.$code.tsx                   # assíncrono público
├── features/{auth,quiz-editor,live-session,async-run,reports}/
├── components/{ui,...}     # shadcn + próprios
├── lib/{api.ts,ws.ts,query.ts,fmt.ts}
└── styles/globals.css

packages/shared/src/
├── schemas/{quiz,question,session,answer,auth,common}.ts   # Zod + tipos
├── realtime/events.ts          # união discriminada de mensagens WS
├── scoring/index.ts            # função pura computeAnswerPoints
├── constants.ts                # limites da §3 de specs/01
├── problem.ts                  # tipo de erro RFC 9457
└── index.ts

packages/db/src/
├── schema/{users,quizzes,questions,choices,sessions,participants,answers,uploads,audit}.ts
├── migrations/                 # geradas por drizzle-kit
├── seed.ts
└── index.ts                    # client + helpers
```

## 4. Fluxo de uma partida ao vivo (visão de sequência)

```
host(web)            server                       jogadores(web)
   │  POST /sessions   │                              │
   │──────────────────>│ cria session + PIN           │
   │  201 {pin}         │                              │
   │  WS hello{host}    │                              │
   │──────────────────>│ join room                    │
   │                    │  <─── POST /join {pin,nick} ─│
   │                    │  ─── 200 {participantToken} ─>
   │                    │  <─── WS hello{player} ──────│
   │                    │  ─── event participant_joined > (p/ host)
   │  WS host_start     │                              │
   │──────────────────>│ state: question_open          │
   │                    │  ─── question_started ───────> (sem gabarito!)
   │                    │  <─── WS answer {choiceIds} ──│
   │                    │  ─── answer_accepted ────────>
   │                    │ [ticker: tempo esgotado]      │
   │                    │  ─── question_closed + stats + leaderboard ──>
   │  WS host_next      │  ─── question_started ... ───>
   │  WS host_end       │  ─── session_finished ───────>
```

Detalhes de mensagens em [`06-realtime-protocol.md`](06-realtime-protocol.md).

## 5. Camadas e regras de dependência

```
routes (http)  →  domain  →  infra  →  db
realtime/*     →  domain  →  infra
web            →  @qq/shared (tipos e zod apenas)   ✗ nunca importa código do server
```

- **Route handlers não contêm regra de negócio.** Handler valida (Zod), chama serviço, serializa.
- **`domain/` é puro** (sem I/O), logo 100% testável.
- **`packages/shared` não pode importar** Node APIs nem React: roda em ambos.
- **Nenhum import cruzado** entre `apps/server` e `apps/web` (só via `@qq/shared`).

## 6. Estratégia de tempo real

- Transporte: **WebSocket puro** em `/ws`, JSON por mensagem, envelope
  `{ v: 1, type, ts, data }`.
- Servidor **autoritativo**: mantém `questionStartedAt`, `deadline`; cliente só desenha o progresso
  com base em `serverTime` recebido no `hello` (offset calculado 1x, com correção a cada `pong`).
- Fechamento de pergunta por **ticker de 250 ms** por sala ativa, mais verificação em todo tick de
  mensagem. Sem `setTimeout` por pergunta (evita drift e leaks).
- Broadcast em fan-out direto para os sockets da sala (Map<sessionId, Room>). 200 sockets é trivial.
- Backpressure: se `socket.bufferedAmount > 1 MB`, descarta eventos de placar (não críticos).

## 7. Deploy

```
docker/
├── Dockerfile          # multi-stage: deps → build web+server → runtime distroless-ish
├── docker-compose.yml  # app + postgres + volume + healthchecks
├── docker-compose.test.yml # postgres efêmero :55432 para testes de integração
└── Caddyfile           # opcional: TLS automático na frente do app
```

- Volume `qq_data:/data` (uploads) e `qq_pg:/var/lib/postgresql/data`.
- Variáveis: ver `specs/12-dev-environment.md` §3.
- Healthcheck: `GET /health` → `{status:"ok",db:"up",version}`.
- Migrações rodam no **entrypoint** (`pnpm db:migrate` com advisory lock) antes de subir o servidor.

## 8. Observabilidade mínima

- Logs JSON (pino) com `requestId`, `userId`, `sessionId`; **nunca** token, senha ou gabarito.
- Contadores úteis em `/health`? Não. Métricas Prometheus ficam no backlog.
- Erros 5xx logados com stack; 4xx em nível `warn` com `code`.

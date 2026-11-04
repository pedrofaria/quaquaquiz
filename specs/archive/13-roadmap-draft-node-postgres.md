# 13 — Roadmap de implementação (a fila de trabalho do agente)

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


Regras:
- Execute **em ordem**. Não pule milestone; não abra duas ao mesmo tempo.
- Cada milestone tem **critério de aceite verificável** — não é "parece pronto", é comando + resultado.
- Ao fechar, marque em [`PROGRESS.md`](PROGRESS.md), crie tag (`v0.x.0`) e siga.
- Estimativa é orientativa (sessões de trabalho de um agente), não prazo de calendário.

---

## M0 — Fundação do repositório (bloqueia tudo)

**Entrega:** monorepo pnpm funcionando, com os comandos de `AGENTS.md` §5 existindo e `pnpm verify`
verde num repo praticamente vazio.

Escopo:
1. `pnpm-workspace.yaml`, `package.json` raiz, `tsconfig.base.json` (strict), ESLint flat + Prettier,
   `.editorconfig`, `.gitignore`, `.env.example`.
2. `packages/shared` (só `constants.ts` + `problem.ts` + `index.ts`), `packages/db` (vazio + config
   drizzle), `apps/server` (Fastify com `/health`), `apps/web` (Vite + React + router com `/` "ok").
3. `docker/docker-compose.dev.yml` (Postgres 5432), `docker-compose.test.yml` (Postgres 55432).
4. Vitest configurado nos 4 pacotes + `globalSetup` de banco de teste.
5. `packages/shared/src/scoring/index.ts` **com testes** (é o melhor primeiro TDD do projeto).
6. CI GitHub Actions com os 8 jobs de `specs/11` §7 (e2e pode ficar `skip` até M4).

**Aceite:**
```bash
pnpm install && pnpm lint && pnpm typecheck && pnpm test && pnpm build   # verde
pnpm dev   # :3000/health -> {"status":"ok",...}  e  :5173 renderiza
docker compose -f docker/docker-compose.dev.yml up -d   # postgres healthy
```
- Cobertura de `packages/shared` = 100% (scoring).
- CI verde no PR.

---

## M1 — Autenticação, usuários e autorização

Requisitos: R-AUTH-01..05, R-ADM-01, `specs/10` §2–4.

Escopo:
- Tabelas `users`, `user_sessions` (migração + Drizzle schema).
- `POST /auth/register|login|logout`, `GET /auth/me`, `POST /auth/password`.
- Argon2id, cookie httpOnly, CSRF double-submit, rate limit de login.
- Middleware `requireAuth`/`requireRole` + `assertCan`.
- Bootstrap do admin por env; `mustChangePassword`.
- Web: `/login`, `/register`, guard de `/app/*`, layout do app com cabeçalho e logout.
- `T-SEC-1`, `T-SEC-2`, `T-SEC-5` verdes.

**Aceite:**
- Login/logout funcionam; senha errada e e-mail inexistente retornam resposta idêntica.
- Matriz de autorização testada (todas as células ❌).
- Usuário sem login em `/app` é redirecionado a `/login?next=`.
- `pnpm test` verde; sem cookie `Secure` em dev e com em prod (testar por env).

---

## M2 — CRUD de quiz e editor

Requisitos: R-QUIZ-01..05, R-QUIZ-07..09, R-PLAT-01.

Escopo:
- Tabelas `quizzes`, `questions`, `choices`, `uploads`.
- Rotas de `specs/05` §4 completas + `validate` + reordenação transacional.
- `domain/quiz-validation.ts` com todas as invariantes `I-QN*`.
- Upload de imagem (`sharp`, magic bytes, WebP) + `GET /uploads/:key`.
- Web: `/app/quizzes` (lista + vazios), `/app/quizzes/:id/edit` (3 colunas de `specs/08` §4),
  autosave, drag-and-drop, tipo `true_false` convertendo alternativas, prévia.
- Componentes base de `specs/09` §5 (Button, Input, Card, Dialog, Toast, Badge, Skeleton, EmptyState).

**Aceite:**
- Criar quiz com 5 perguntas e imagens, reordenar, validar e recarregar sem perda (e2e `E2E-1` parcial).
- `T-QV-1..4` verdes.
- Imagem enviada é servida em `/uploads/*.webp` e EXIF foi removido (teste verifica ausência de
  metadados).

---

## M3 — Sessão ao vivo: lobby e entrada

Requisitos: R-LIVE-01..03, R-AUTH-05, `specs/06` §1.

Escopo:
- Tabelas `sessions`, `participants`; snapshot (`question_order`, `settings`).
- `POST /sessions`, `GET /sessions/:id`, `POST /play/:pin/join`, `GET /play/:pin`.
- `realtime/socket.ts` (plugin WS, handshake `hello` com timeout de 10 s, heartbeat), `hub.ts`
  (Map de salas), `room.ts` (estado + sequência), `clock.ts` (injetável).
- Eventos: `session_state`, `participant_joined`, `participant_left`, `hello_ok`, `ping/pong`.
- Web: `/host/:id` no estado lobby (PIN gigante, QR, lista de apelidos), `/play/:pin` (PinInput +
  apelido + sugestão aleatória), `/play/:pin/lobby`.
- PIN único com retry em colisão (índice parcial) + `domain/pin.ts`.

**Aceite:**
- `POST /sessions` gera PIN de 6 dígitos; segundo host não consegue o mesmo PIN (teste de colisão
  forçada com mock do gerador).
- 3 navegadores entram e aparecem em < 1 s na tela do host.
- Apelido duplicado → 409 com mensagem correta.
- `T-WS-1` (timeout de hello) e `T-WS-2` (jogador mandando `host_start`) verdes.

---

## M4 — Partida ao vivo: perguntas, respostas, placar

Requisitos: R-LIVE-04..08, R-LIVE-10..11, `specs/07` inteiro, `specs/06` §2–§8.

Escopo:
- Máquina de estados completa (`specs/03` §3), ticker de 250 ms fechando por tempo.
- `host_start/host_close/host_next/host_end`, `answer` com validação e grace de 500 ms.
- Persistência de `answers` (unique) + atualização de `score`/`streak` transacional.
- `sanitize.ts` + eventos `question_started`, `answer_accepted/rejected`, `question_closed`,
  `answer_stats`, `leaderboard_update`, `session_finished`.
- Reconexão completa (token, `state`, idempotência).
- Web: `/play/:pin/game` (ChoiceButton, timer, multi_choice com confirmar, feedback),
  `/host/:id` (pergunta no telão, revelação, placar), `/play/:pin/result`, pódio.
- `T-WS-3..8`, `T-ST-1..5`, `T-SEC-3`, `E2E-1`, `E2E-2`.

**Aceite:**
```bash
pnpm test            # todos os T-* acima verdes
pnpm test:e2e        # E2E-1 e E2E-2 verdes (1 host + 3 jogadores)
```
- Partida de 3 perguntas completa do lobby ao pódio nos testes e2e.
- Varredura de gabarito (`T-SEC-3`) verde.
- Reconexão: fechar aba, reabrir pelo PIN, score e `answeredCurrent` corretos.

---

## M5 — Relatórios e exportação

Requisitos: R-REP-01..04, `specs/05` §8.

Escopo:
- `GET /sessions` (histórico paginado), `GET /sessions/:id/results`, `GET /sessions/:id/export.csv`.
- Cálculo de ranking com desempate de `specs/07` §6; stats por pergunta; `avgElapsedMs`.
- Web: `/app/sessions` (tabela + filtros), `/app/sessions/:id/results` (ranking, gráfico de barras
  por pergunta, distribuição por alternativa), botão de exportação.
- Dashboard `/app` com contadores e sessões recentes.

**Aceite:**
- CSV abre no LibreOffice/Excel pt-BR com acentos corretos (BOM + `;`), uma coluna por pergunta,
  valores `ACERTO`/`ERRO`/vazio.
- Relatório de sessão ativa retorna 403 `SESSION_NOT_FINISHED`.
- `Σ answers.points_awarded === participants.score` no relatório (teste de consistência §5).

---

## M6 — Modo assíncrono

Requisitos: R-ASYNC-01..05, `specs/05` §7, `specs/08` §5.

Escopo:
- `POST /sessions/async`, `GET /a/:code`, `/start`, `/answers`, `/finish`.
- `speedScoring` forçado a `false`; sem gabarito até `finish`; revisão final com explicação.
- Regras de `expiresAt`, `maxResponses`, idempotência por pergunta.
- Web: `/a/:code` → `/a/:code/quiz` → `/a/:code/done`; gerador de link + QR no app.
- `E2E-4`.

**Aceite:**
- Link funciona em navegador anônimo; resposta não pode ser refeita; revisão mostra gabarito só no fim.
- Link expirado → 410 `LINK_EXPIRED` com tela amigável.
- `maxResponses` atingido → 409 com mensagem correta.

---

## M7 — Administração e auditoria

Requisitos: R-ADM-01..03.

Escopo:
- Rotas `/admin/*`, `audit_log` nas ações sensíveis, `/app/admin/users` (tabela, criar host,
  ativar/desativar, bloqueio do último admin).
- Configurações da instância (nome exibido no cabeçalho e no lobby; logo opcional via upload).

**Aceite:**
- Admin cria host, host loga e vê só os próprios quizzes.
- Desativar o último admin → 409 `LAST_ADMIN`.
- Ações sensíveis aparecem em `audit_log` (teste verifica 3 registros após o fluxo).

---

## M8 — Polimento, acessibilidade e i18n

Requisitos: R-PLAT-01..05, `specs/08` §6–§9, `specs/09`.

Escopo:
- Todos os estados de UI (§6 de `specs/08`) em todas as telas; checklist §9 cumprido.
- Rota dev `/app/_design` com o manual vivo de componentes.
- Auditoria de acessibilidade: `axe-core` no e2e (0 violações `critical`/`serious`), navegação por
  teclado testada, `prefers-reduced-motion`.
- i18n: extrair strings para `lib/i18n/pt-BR.ts` com `t('chave')` (sem biblioteca pesada; mapa tipado).
- Performance: code-splitting por rota, imagens com `loading="lazy"` e proporção reservada; Lighthouse
  mobile ≥ 90 em Performance/Acessibilidade na home e no editor.

**Aceite:**
- `pnpm test:e2e` inclui checagem de axe sem violações graves.
- Nenhuma string solta em inglês na UI (teste varre `src/**/*.tsx` por literais de texto fora de
  `i18n`).
- Lighthouse ≥ 90 (relatório anexado no PR).

---

## M9 — Empacotamento, carga e entrega

Requisitos: R-PLAT-03/04, `specs/12` §6–§8, `specs/01` §4.

Escopo:
- `docker/Dockerfile` multi-stage + `docker-compose.yml` + `Caddyfile`; entrypoint com migração sob
  advisory lock; volume de uploads; healthchecks.
- `scripts/load/live-200.js` (k6): 1 host + 200 jogadores, 10 perguntas, thresholds
  `p95 question_started < 250 ms`, erros < 0,5%.
- README de instalação (quickstart + backup/restore) validado numa máquina limpa (ou container
  limpo).
- Tag `v1.0.0`.

**Aceite (a demo de `specs/01` §4 inteira):**
```bash
docker compose up -d --build
curl -s localhost:3000/health          # {"status":"ok","db":"up"}
pnpm test:load                          # thresholds verdes com 200 jogadores
# roteiro manual de 7 passos de specs/01 §4 concluído e registrado em PROGRESS.md
```
- Nenhuma chamada de rede externa durante uma sessão (DevTools Network em branco para hosts
  externos).
- Restore de backup em instância limpa recupera sessões e relatórios.

---

## Resumo de dependências

```
M0 ──► M1 ──► M2 ──► M3 ──► M4 ──► M5 ──► M7 ──► M8 ──► M9
                        └──► M6 ──┘
```

M6 pode rodar em paralelo a M5/M7 se M4 estiver fechada. M8 e M9 exigem todo o resto.

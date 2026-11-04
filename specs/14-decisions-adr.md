# 14 — Registro de decisões (ADR)

> ⚠️ **Os ADRs 0001–0015 abaixo são do draft (Node/Postgres/Docker) e foram revogados** pelo pivot
> de 2026-11-03 — mapa de revogação em [`16-project-constraints.md`](16-project-constraints.md) §4.
> Continuam válidos apenas: **ADR-0005** (multi_choice all-or-nothing), **ADR-0008** (WS nativo),
> **ADR-0011** (pt-BR) e **ADR-0015** (scoring).
>
> **Novos ADRs começam em `ADR-0100`** e vão no fim deste arquivo, no mesmo formato
> (`specs/templates/adr.md`). Decisão do dono do produto (C-xx em `CAPTURE`) **não** é ADR — ela vive
> nos docs numerados; ADR é para escolha técnica do agente.

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


Formato: **contexto → decisão → alternativas → consequências**. Status: `Aceito` (não reabrir),
`Proposto` (pode mudar com justificativa), `Substituído por ADR-xxxx`.

Você **deve** adicionar um ADR quando: escolher dependência não listada em `specs/02`, mudar
contrato público, resolver ambiguidade da spec, ou tomar decisão que alguém questionaria depois.

---

## ADR-0001 — Licença do projeto
**Status:** Proposto · **Data:** 2026-11-03
**Contexto:** Instituições (escolas/igrejas) podem querer hospedar e talvez modificar.
**Decisão:** AGPL-3.0 (default proposto). Self-hosting irrestrito; modificações distribuídas como
serviço devem abrir o código. Copyleft protege contra "open core" fechado por terceiros.
**Alternativas:** MIT/Apache-2.0 (mais permissivo, permite SaaS fechado); proprietária.
**Consequências:** Arquivo `LICENSE` e aviso no README; **confirmar com o dono do produto antes de
publicar** (é a única decisão que pode travar M0 por razão não técnica).

## ADR-0002 — PostgreSQL em vez de SQLite
**Status:** Aceito
**Contexto:** 200 jogadores enviando respostas em um pico de ~3 s; relatórios com agregação;
necessidade de backup quente.
**Decisão:** PostgreSQL 16 em container.
**Alternativas:** SQLite (zero ops, mas writer único e sem concorrência real, `jsonb` limitado,
backup com lock); MySQL (sem vantagem aqui).
**Consequências:** Um container extra no compose; testes exigem Postgres real (porta 55432).

## ADR-0003 — Um único processo Node (HTTP + WS + SPA)
**Status:** Aceito
**Contexto:** Single-tenant, baixo volume, operação por não-especialista.
**Decisão:** Fastify serve API, WS e os estáticos da SPA na mesma porta 3000.
**Alternativas:** Front em CDN/Nginx separado (mais peças, CORS/WS config, mais um artefato);
microsserviços (complexidade desproporcional).
**Consequências:** Deploy de 1 imagem; front e back acoplados no mesmo build; escala = uma instância
vertical (suficiente para o alvo).

## ADR-0004 — Estado de sala em memória, resultado durável no banco
**Status:** Aceito
**Contexto:** Broadcast para 200 sockets precisa de baixa latência e não vale uma escrita por evento.
**Decisão:** `Map<sessionId, Room>` no processo guarda estado volátil (conectados, contadores,
deadline). `answers`, `participants` e o status da sessão são persistidos.
**Alternativas:** Redis pub/sub (uma peça a mais, só necessária com >1 réplica); tudo no banco
(latência e carga inúteis).
**Consequências:** **Sem escala horizontal** e perda de estado volátil em restart (jogadores
reconectam e recebem `session_state` reconstruído do banco). Escalar exigirá Redis (backlog B-08).

## ADR-0005 — `multi_choice` sem crédito parcial
**Status:** Aceito
**Contexto:** Pontuação parcial em múltipla escolha é ambígua e difícil de explicar ao jogador.
**Decisão:** All-or-nothing: acerta só quem marca exatamente o conjunto correto.
**Alternativas:** Proporcional ao número de corretas marcadas (penaliza "marcar tudo"); parcial +
penalidade por erro.
**Consequências:** Regra simples, testável, fácil de explicar no telão. Se o cliente pedir parcial,
vira ADR novo + mudança em `specs/07` e no snapshot de settings.

## ADR-0006 — Uma tabela `sessions` para `live` e `async`
**Status:** Aceito
**Contexto:** Relatórios, CSV, autorização e respostas são idênticos nos dois modos.
**Decisão:** Uma entidade `Session` discriminada por `mode`, com `pin` (live) ou `join_code` (async),
garantidos por `CHECK`.
**Alternativas:** Duas tabelas (`live_sessions`, `async_runs`) — duplicaria relatório e resposta.
**Consequências:** `status` tem dois conjuntos de valores; validação no app precisa olhar o `mode`.

## ADR-0007 — Apelido único só em partida ao vivo
**Status:** Aceito
**Contexto:** No assíncrono, várias pessoas podem se chamar "Ana"; bloquear seria hostil.
**Decisão:** `UNIQUE (session_id, nickname_key)` apenas para `mode='live'`.
**Alternativas:** Único sempre (frustra usuários); nunca único (confunde placar ao vivo).
**Consequências:** O índice é global na tabela — a unicidade por modo é validada em código
(`I-P2`). Testar explicitamente esse caso.

## ADR-0008 — WebSocket nativo (`ws`) em vez de Socket.IO
**Status:** Aceito
**Contexto:** Precisamos de mensagens JSON, salas, reconexão simples e nenhum fallback legado.
**Decisão:** `@fastify/websocket` (sobre `ws`) com protocolo próprio versionado (`specs/06`).
**Alternativas:** Socket.IO (traz reconexão/rooms prontos, mas ~40 KB, protocolo opaco e
acoplamento); SSE + POST (mais simples, porém sem caminho bidirecional no host).
**Consequências:** Implementar reconexão/backoff e heartbeat manualmente (60 linhas); ganho de
controle e payload mínimo. Protocolo documentado permite testar sem cliente JS.

## ADR-0009 — Drizzle ORM
**Status:** Aceito
**Contexto:** Precisamos de SQL previsível, tipos fortes e migrações versionadas sem runtime pesado.
**Decisão:** Drizzle + `postgres-js`, migrações geradas e commitadas.
**Alternativas:** Prisma (engine binária, cold start, menos controle de SQL); Kysely (bom, mas sem
gerador de migração maduro); SQL puro (perde tipos).
**Consequências:** Agregações complexas escritas em `sql` template; schema TS é a verdade e o doc
`specs/04` deve acompanhar.

## ADR-0010 — REST + WebSocket, sem GraphQL
**Status:** Aceito
**Contexto:** Superfície pequena, um único cliente, tempo real já resolvido por WS.
**Decisão:** REST versionado (`/api/v1`) com OpenAPI como contrato executável.
**Alternativas:** GraphQL (overhead de schema/resolvers, subscriptions duplicando o WS); tRPC
(ótimo DX, mas acopla cliente e servidor e dificulta contrato público/testes externos).
**Consequências:** Validação de contrato em CI; cliente usa TanStack Query + `fetch`.

## ADR-0011 — UI só em pt-BR, com estrutura de i18n
**Status:** Aceito
**Contexto:** Público inicial é brasileiro; traduzir agora custa e não gera valor.
**Decisão:** Todos os textos vêm de um mapa tipado `lib/i18n/pt-BR.ts`; nenhuma string hardcoded em
componente. Sem biblioteca de i18n no MVP.
**Alternativas:** `react-i18next` desde já (peso e cerimônia desnecessários); strings inline
(impossibilita tradução futura e quebra o teste de literais).
**Consequências:** Adicionar `en.ts` no futuro é mecânico; teste no CI proíbe literais de texto em
`src/**/*.tsx` fora do mapa.

## ADR-0012 — Sem Redis, sem fila, sem worker separado
**Status:** Aceito
**Contexto:** Fechamento de pergunta por tempo e limpeza de órfãos são as únicas tarefas agendadas.
**Decisão:** `setInterval` de 250 ms dentro do processo (ticker de salas) + tarefa no boot.
**Alternativas:** BullMQ/Redis (infra e ops extras para nada).
**Consequências:** Tarefas morrem com o processo (aceitável); se surgir e-mail/webhook, reavaliar.

## ADR-0013 — Login por e-mail/senha; sem OAuth no MVP
**Status:** Aceito
**Contexto:** Instituições pequenas; OAuth exige registro de app e dependência de provedor externo
(conflita com P-05 "sem chamada externa").
**Decisão:** Credenciais próprias com Argon2id; admin bootstrapado por env.
**Alternativas:** Google OIDC (backlog B-06/B-07), magic link (exige SMTP inexistente).
**Consequências:** Fluxo de "esqueci a senha" fica fora (admin reseta). Documentar no deploy.

## ADR-0014 — Participante sem conta; token opaco por participante
**Status:** Aceito
**Contexto:** P-01 exige entrar em 10 s; ao mesmo tempo precisamos impedir que alguém responda em
nome do outro ou vote duas vezes.
**Decisão:** Identidade efêmera: `participantToken` de 32 bytes, guardado como `sha256`; validado no
WS e nas rotas `/play/*`; único por dispositivo/aba.
**Alternativas:** Exigir conta (mata a conversão); só `participantId` (trivialmente forjável).
**Consequências:** Token perdido (limpar storage) = jogador precisa reentrar com o mesmo apelido
(permitido se a sessão ainda está aberta e o apelido é `kicked_at IS NULL`... na prática: reentra e
recebe novo participante). Documentar esse caso na UI ("se você limpar os dados do navegador,
reentre").

## ADR-0015 — Pontuação por velocidade com piso de 50%
**Status:** Aceito
**Contexto:** Precisa ser simples de explicar e não punir quem tem internet ruim.
**Decisão:** `speedFactor ∈ [0.5, 1]` linear no tempo (`specs/07` §2) + streak até +300.
**Alternativas:** Sem bônus de velocidade (menos emoção); piso de 20% (penaliza conexões lentas).
**Consequências:** Todos que acertam ganham algo; diferença máxima entre rápido e lento = 2×.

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

---

## ADR-0100 — Sem evento `progress` na v0; o painel faz polling
**Status:** Aceito
**Contexto:** `specs/05` §7.4 previa um evento `progress` (1/s) para o painel saber quantos já
responderam. Com o placar parcial sendo recomputado no servidor a cada fechamento, o painel precisa
de muito pouco: quem está na sala e como está o placar.
**Decisão:** o painel consulta `GET /api/admin/quizzes/{id}/participants` e `.../results` a cada 2 s
enquanto a tela está aberta. O evento `progress` não é emitido na v0.
**Alternativas:** emitir `progress` no ticker (mais código e mais frames para 1 número); SSE.
**Consequências:** uma requisição HTTP por painel aberto a cada 2 s — irrelevante para o uso (1
apresentador). Se um dia houver placar de projetor em outra máquina, o evento volta.

## ADR-0101 — Identidade do jogador é o cookie `<quizID>.<participantID>`
**Status:** Aceito
**Contexto:** `specs/20` §2 pedia sessão em cookie para sobreviver a reload; o draft antigo falava em
token opaco de 32 bytes com hash em banco — não há banco (R3).
**Decisão:** cookie `qq_participant`, `HttpOnly`, `SameSite=Lax`, 12 h, valor `<quizID>.<uuidv4>`.
O UUID é o id do participante na sala; 122 bits aleatórios tornam adivinhação inviável. O servidor
confere que o participante existe naquela sala.
**Alternativas:** assinar o cookie (HMAC) — não agrega, já que o valor é aleatório e efêmero.
**Consequências:** reiniciar o processo invalida o cookie (sala não existe) e o jogador volta para a
tela de nome — comportamento aceito (P-41).

## ADR-0102 — `POST /api/admin/quizzes/{id}/next`
**Status:** Aceito
**Contexto:** `specs/19` diz que o apresentador conduz o ritmo, mas `specs/05` só tinha
`start`/`stop`. Sem um comando de avanço, a partida trava no reveal.
**Decisão:** rota `next` abre a próxima pergunta; com a pergunta ainda aberta responde 409
`QUESTION_OPEN`; depois da última pergunta devolve o quiz como `finished`.
**Consequências:** o painel ganha o botão “Próxima pergunta”.

## ADR-0103 — `reveal` usa a ordem exibida
**Status:** Aceito
**Contexto:** com `randomizeChoices`, o cliente só conhece a ordem que recebeu; mandar o índice
correto na ordem do arquivo faria o app destacar a alternativa errada.
**Decisão:** `reveal.correct` e `reveal.counts[]` são expressos na **ordem exibida**; o `.md` de
resultado continua na ordem do arquivo (é registro do quiz, não da tela).
**Consequências:** um único lugar traduz índices (sala), e o teste `TestReveal_UsesDisplayOrder`
guarda a regra.

## ADR-0104 — Um socket por identidade
**Status:** Aceito
**Contexto:** duas abas do mesmo jogador, ou o painel aberto duas vezes, duplicavam eventos e
podiam responder duas vezes.
**Decisão:** o servidor guarda o socket por identidade (`player:<id>` / `admin:<quizID>`); ao abrir
um novo, fecha o anterior com código 4409. O painel precisa de `?token=...&quiz=<id>`; o jogador é
identificado só pelo cookie.
**Consequências:** abrir o painel em outra aba derruba a primeira — esperado e explícito (`4409`).

## ADR-0105 — `leaderboardTime`: avanço automático depois do parcial

**Status:** Aceito
**Contexto:** a spec diz que o apresentador conduz o ritmo (`03`, `19` L-3, `01` R-LIVE-04) e o avanço é manual via `next` (ADR-0102). O dono pediu uma forma de o parcial com placar ser mostrado por um tempo e a próxima pergunta abrir sozinha. O único registro de avanço automático estava em `08-ux-flows` (“8 s ou [Próxima]”), que está aposentado.
**Decisão:**
- Nova chave `config.leaderboardTime` (duração, mesma sintaxe de `questionTime`, `18` §2.2/V-14). Padrão `0s` = manual, igual ao comportamento atual.
- Vale só com `showLeaderboard: true`; sem placar não há parcial para cronometrar.
- O **servidor** conta o tempo (é a autoridade, `AGENTS` §3.5) e abre a próxima pergunta quando o tempo acaba. Se o apresentador clicar “Próxima” antes, o cronômetro é cancelado.
- Depois da última pergunta, o avanço automático finaliza a partida e grava o `.md` exatamente como o caminho manual (L-5/L-9, D-42).
**Alternativas:** avanço automático também para a revelação (rejeitado pelo dono: só o parcial); padrão automático com 8 s (rejeitado: muda quizzes existentes).
**Consequências:** o `.md` e o estado do quiz precisam ser gravados também quando o avanço é automático, por isso o gatilho de finalização vive em `httpapi`, não só em `session`.

## ADR-0106 — Cores do estado `selected` da alternativa (jogador)

**Status:** Aceito
**Contexto:** o estado selecionado usava `border-primary bg-primary/10 font-semibold` — a cor de marca
do tema (`--ui-primary`, herdada do Nuxt UI e hoje um verde-claro, `oklch(72.3% .219 149.579)` =
`green-500` `#00c950`) como um véu de 10 % no fundo. Medido: esse véu sobre o branco dá **1,09:1** —
praticamente indistinguível do card (o dono descreveu como *"fica com fundo branco"*) — e a borda
`primary` dá **2,22:1** contra o branco, abaixo dos 3:1 que o WCAG 1.4.11 pede para indicador de
estado. A pílula A–F continuava `bg-gray-100` e o texto, herdado do app (`oklch(37,2% .044 257.287)`),
já era legível (9,5:1) e não mudava — ou seja, o defeito era **ver qual alternativa estava marcada**,
e o único sinal era uma cor (contrariando `20` §D-54 e `09` §9 "cor + ícone"). A regra de tokens de
`09` §2 (`--qq-*`, proibido literal) descreve um `globals.css` que não existe no código: a
implementação vigente usa Nuxt UI v4 + utilitários Tailwind.
**Decisão:**
- O estado `selected` **não usa a cor de marca**. Usa um par fixo, independente do tema: fundo
  `emerald-50`, borda `emerald-600`, texto `gray-800` semibold, anel `emerald-600/25`, e a pílula A–F
  vira `bg-emerald-700` com letra branca.
- O mesmo par vale para a alternativa correta no `reveal` (`emerald-600` no lugar de `green-500`, que
  com texto branco só atinge 3,3:1).
- Contraste medido: borda `emerald-600` contra o branco **3,67:1** (passa 1.4.11); texto sobre o fundo
  de seleção **13,9:1** (AAA); letra branca na pílula `emerald-700` **5,4:1** (AA). O véu de fundo
  segue discreto de propósito (1,05:1): quem carrega o estado é borda + pílula + texto + check.
- A seleção **não é só cor**: entra um ícone de check (com `aria-hidden`) e o `aria-label` ganha o
  sufixo "(selecionada)", atendendo quem não distingue verde e quem usa leitor de tela.
- Os limites ficam guardados por teste (`web/src/lib/color.test.ts`, cálculo WCAG em
  `web/src/lib/color.ts`), inclusive os valores reprovados do estado antigo — trocar a paleta por um
  verde claro volta a quebrar o CI em vez de voltar a ficar invisível.
**Alternativas:** escurecer a marca do tema (rejeitado: a marca também pinta botões grandes da tela
do host e perderia identidade); manter fundo fraco e só escurecer o texto (rejeitado: 4,5:1 no limite
não separa bem a alternativa marcada das outras); marcar com borda apenas (rejeitado: sinaliza mal em
tela de celular com sol).
**Consequências:** o design system deixa de ter uma única cor de destaque derivada da marca para os
estados de alternativa; a paleta de `ChoiceButton` (6 cores) segue em aberto para a tela do telão, que
ainda não usa essas classes.

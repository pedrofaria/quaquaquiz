# CAPTURE — descoberta bruta (NÃO NORMATIVO)

> **Este arquivo não é spec.** O agente implementador **não** constrói nada a partir daqui.
> É o caderno de campo: o que o humano disse, na ordem em que disse, antes de virar requisito.
>
> Fluxo: `CAPTURE` → consolidação → promove para `specs/00..15` (com ID `R-xx`) → vira contrato.
> Uma entrada só morre daqui quando existe um documento numerado que a contém (ou um ADR que a
> rejeita).

## Fase atual

**Fase 1 — Descoberta abstrata.** O dono do produto fala em alto nível; ninguém escreve requisito
ainda. Objetivo desta fase: entender *o problema, o público e o formato* — não a solução.

## Convenções de captura

- Cada ideia recebe `C-nn` (sequencial), com a data e uma tag de área.
- Tags: `[visão]` `[público]` `[escopo]` `[fora]` `[stack]` `[ux]` `[dados]` `[negócio]` `[risco]`.
- Ideia **não** é requisito: só vira `R-xx` na consolidação.
- Se uma fala contradiz o draft atual, registre nos dois lados ("CS-nn" = contradição/estado a
  revisar do draft) — o draft cede, a fala mais recente vence.
- Nada de "eu acho que você quis dizer" — a captura é literal, com minhas perguntas de
  esclarecimento separadas em `Perguntas em aberto`.

## Modo de trabalho (acordado com o dono do produto)

**Incremental, mensagem por mensagem.** A cada fala do dono:

1. Registro literal em `CAPTURE` com `C-nn` + tag.
2. Se o assunto já estiver concreto o suficiente, **atualizo/crio o doc numerado correspondente no
   mesmo turno** (não espero "consolidar tudo").
3. Se o assunto é novo e não cabe em nenhum doc `00..15`, **crio um doc novo** com o próximo número
   livre e registro no `INDEX.md`.
4. Respondo sempre com: **o que mudei** (arquivo por arquivo, em uma linha cada) + **o que ficou em
   aberto**. Sem resumo longo do que já está escrito.
5. Contradições aparecem nas duas pontas (`C-nn` ↔ `CS-nn`); o draft cede.

Regra de ouro: **nunca inventar detalhe que não foi dito.** Lacuna fica marcada como `⏳ pendente`
na tabela do doc, não preenchida por dedução.

## Captura

| # | Data | Tag | Fala / ideia |
|---|---|---|---|
| C-01 | 2026-11-03 | [visão] | Projeto "quaquaquiz": "All in one quiz platform" (IDEA.md). |
| C-02 | 2026-11-03 | [visão][escopo][stack] | "plataforma de quiz que seja muito simples de usar em todos os sentidos... requer zero ou quase nada de configuração, tudo em memoria, ou seja, sem banco de dados, o quiz em um arquivo yaml que seja muito simples de editar e o resultado em um arquivo MD apenas para registro e um frontend feito para celular para acessar o quiz." |
| C-03 | 2026-11-03 | [stack][escopo] | "Todo o projeto precisa ser empacotado em um unico binario." |
| C-04 | 2026-11-03 | [stack] | "Quero que o codigo do servidor seja escrito em golang e o frontend em vue.js com nuxt.ui para os componentes." |
| C-05 | 2026-11-03 | [segurança][ux] | "ao iniciar o quaquaquiz, um link para o painel de administração precisa ser jogado no output para poder acessa-lo. um token randomico precisa ser gerado toda vez que o projeto é iniciado. no link do admin, precisa ter o token na querystring para poder autenticar. esse é o nivel maximo de segurança que vamos ter para o painel de administração." |
| C-06 | 2026-11-03 | [escopo][dados] | "visualizar todos os quiz disponiveis para rodar com a opção de entrar na administração de um quiz em específico. (buscar no mesmo diretorio do binario todos os arquivos como padrao `<algum nome>.qqq.yaml`)" |
| C-07 | 2026-11-03 | [escopo][ux] | "na tela de administração de um quiz, poderemos editar o quiz, compartilhar quiz (link, qr code), lista de usuarios conectados (opção de remover/banir um usuario), iniciar ou parar um quiz e um visualizador de resultados." |
| C-08 | 2026-11-03 | [escopo] | "importar um arquivo de quiz novo." |
| C-09 | 2026-11-03 | [escopo] | "Criar um novo quiz." |
| C-10 | 2026-11-03 | [dados][escopo] | Exemplo de `.qqq.yaml` (name, config{randomizeQuestions, randomizeChoices, showLeaderboard, allowLateJoin, speedScoring, questionTime}, questions[{prompt, correct, choices}]) + "Obviamente ainda não sei todas as possiveis configurações. falaremos disso depois." |
| C-11 | 2026-11-03 | [dados] | "internamente, todo arquivo de quiz ganha um id aleatorio de 4 numeros inteiros positivo." |
| C-12 | 2026-11-03 | [dados] | P-37 → **memória** (o id não é persistido; novo a cada boot). |
| C-13 | 2026-11-03 | [dados][ux] | P-38 → **sim**, o id substitui o nome do arquivo na URL · P-39 → faixa **1000–9999**. |
| C-14 | 2026-11-03 | [ux] | P-40 → dono respondeu "não entendi"; pergunta **reformulada e em aberto**. |
| C-15 | 2026-11-03 | [ux] | P-40 → "aparece na tela": o id/código do quiz é exibido na tela (além de estar no link/QR). |
| C-16 | 2026-11-03 | [stack] | "quando inicia o servidor, precisa testar se a porta 80 esta disponivel. se nao estiver, tenta a 8000, se nao tiver tenta a 8001 e por ai vai." → `17` §1.1 |
| C-17 | 2026-11-03 | [stack] | P-45 → **"precisa ser o 0.0.0.0 sempre"** (bind em todas as interfaces). |
| C-18 | 2026-11-03 | [stack] | P-44 → varredura até **8999**. |
| C-19 | 2026-11-03 | [stack][ux] | P-46 → **sim**, existe flag para forçar porta. |
| C-20 | 2026-11-03 | [stack] | P-47 → porta forçada ocupada **falha** (não cai na varredura). |
| C-21 | 2026-11-03 | [stack] | P-48 → forma da flag: **`-p 80` ou `--port=80`**. |
| C-22 | 2026-11-03 | [escopo][ux] | Fluxo do admin: boot → painel → importar/criar/visualizar → revisar → **habilitar** (quiz desabilitado não é acessível nem sabendo o id) → jogadores online → **iniciar** → prévia do placar → ao fim: finaliza, desabilita e grava `results/<nome do quiz>.qqq.YYYYMMDD-HHIISS.md`. Detalhado em [`19-quiz-lifecycle.md`](19-quiz-lifecycle.md). |
| C-23 | 2026-11-03 | [dados] | P-49 → `<nome do quiz>` = **nome do arquivo** (sem `.qqq.yaml`). |
| C-24 | 2026-11-03 | [dados] | P-50 → timestamp em **fuso local**. |
| C-25 | 2026-11-03 | [escopo] | P-51 → encerrar no meio **grava o parcial**. |
| C-26 | 2026-11-03 | [escopo] | P-52 → quiz pode ser **reabilitado e rodar de novo** (novo arquivo). |
| C-27 | 2026-11-03 | [escopo] | P-53 → vários quizzes podem rodar **ao mesmo tempo** ("acho difícil de acontecer, mas pode sim"). |
| C-28 | 2026-11-03 | [escopo] | P-54 → finalização **automática e manual**, as duas possíveis. |
| C-29 | 2026-11-03 | [dados] | P-55 → a marca de parcial vai **no nome do arquivo** (`…-PARCIAL.md`). |
| C-30 | 2026-11-03 | [escopo][ux] | Fluxo do jogador: raiz (digita id) **ou** link/QR → tela de inicialização (nome de **até 64 chars**) → **[Entrar]** → sessão criada e **guardada em cookie** (reload não perde) → conecta por **WebSocket** → lobby (nomes por **ordem de chegada**) → admin inicia → pergunta + opções → escolhe e **[Enviar]** → fim do tempo **ou** todos responderam → **placar parcial: top 5, "…", sua posição** → repete → fim: **placar geral com todos os usuários ativos**. Detalhado em [`20-player-flow.md`](20-player-flow.md). |
| C-31 | 2026-11-03 | [ux] | Correção de C-30: nome do jogador é **2 a 20 caracteres** (não 64). |
| C-32 | 2026-11-03 | [ux] | Correção de C-30: **não** existe escolher+enviar — é **toque único**, e o jogador **pode alterar** a resposta; opcionalmente uma **configuração** torna a resposta travada no primeiro toque. |
| C-33 | 2026-11-03 | [ux] | P-58 → na parcial: **total de pessoas por resposta**, com a **opção correta em destaque**, + parcial do leaderboard. |
| C-34 | 2026-11-03 | [ux] | P-57 → `showLeaderboard: false` ⇒ jogador **não** vê placar. |
| C-35 | 2026-11-03 | [ux] | P-60 → late join entra e espera a **próxima** pergunta. |
| C-36 | 2026-11-03 | [ux] | P-61 → duas abas = **um jogador** ("o cookie da sessão deve resolver isso"). |
| C-37 | 2026-11-03 | [ux] | P-63 → existe tela de **tempo esgotado**. |
| C-38 | 2026-11-03 | [ux] | P-64 → jogador **vê o tempo restante**. |
| C-39 | 2026-11-03 | [ux] | P-59 → dono não entendeu; pergunta reformulada (quem aparece no placar final), **em aberto**. |
| C-40 | 2026-11-03 | [ux] | P-59 → opção **(2): só quem está conectado no momento do fim** aparece no placar geral (e no `.md`). |
| C-41 | 2026-11-03 | [ux] | **Revê C-40:** P-59 → opção **(1)**: aparece **todo mundo que entrou no quiz**, inclusive quem desconectou no meio ou foi banido ("a opção 1 é mais simples mesmo"). |
| C-42 | 2026-11-03 | [processo] | Layout do `.md` de resultado **proposto** (`19` §3.1). Pergunta do dono: "já temos insumo para uma v0?" → resposta: sim, com 22 defaults aprovaveis em [`21-v0-decisions.md`](21-v0-decisions.md). |
| C-43 | 2026-11-03 | [processo] | Nome do contrato é **`AGENTS.md`** (plural); `AGENT.md` era arquivo errado. |
| C-44 | 2026-11-03 | [stack] | Vue/Nuxt UI: **"não precisa necessariamente usar o Nuxt 4... pode ser um vue.js puro usando apenas os componentes do NuxtUI... veja o que for mais simples"** → decidido **Vue 3 + Vite + Nuxt UI (plugin Vite), sem Nuxt**. |

> C-05…C-09 estão detalhados (com decorrências e pendências) em
> [`17-server-and-admin.md`](17-server-and-admin.md).
> C-10 está decodificado em [`18-quiz-yaml-format.md`](18-quiz-yaml-format.md), com a fixture
> literal em `specs/reference/quiz.sample.qqq.yaml`.

> C-02 desdobrado em R1…R6 e C-03 em R7 em [`16-project-constraints.md`](16-project-constraints.md) §1.

## Draft atual — o que está sendo questionado

O `specs/` como está é um **draft de organização**. Estas escolhas foram tomadas por delegação
("proponha") e ficam em revisão durante esta fase:

| ID | Assunção do draft | Status |
|---|---|---|
| CS-01 | MVP = quiz ao vivo (Kahoot-like) + assíncrono + relatórios/CSV | **superado por C-02** (resultado é só registro em MD) |
| CS-02 | Stack TypeScript/Fastify/React/Postgres, 1 processo | **superado**: TS/Postgres fora (C-02/C-03); stack real = Go + Vue/Nuxt UI (C-04), já em `02-architecture` |
| CS-03 | Single-tenant, self-hosted, Docker | **superado por C-03** (distribuição = 1 binário) |
| CS-04 | Sem contas para jogador (PIN + apelido); login só host/admin | **a revisar**: sem banco, login não tem onde existir → P-09 |
| CS-05 | pt-BR apenas; acessibilidade AA | **mantida** até haver fala contrária |
| CS-06 | Licença AGPL-3.0 | **bloqueio aberto** (único) |

> Regra aplicada: a fala mais recente vence o draft. Os 11 docs afetados receberam banner de
> `SUPERADO` e o detalhe da revogação está em [`16-project-constraints.md`](16-project-constraints.md) §4.

## Perguntas em aberto

> Só o que realmente muda o rumo. Não interrompo a fala para perguntar coisas que o próprio
> discurso vai responder.

Nenhuma pergunta foi feita ainda — a fase é de descoberta e o discurso do dono ainda vai respondê-las.
As 12 perguntas que **precisam** de resposta antes de fechar a spec do pivot estão tabeladas em
[`16-project-constraints.md`](16-project-constraints.md) §5 (P-01…P-12), ordenadas por quanto mudam
o rumo. Nenhuma trava a captura.

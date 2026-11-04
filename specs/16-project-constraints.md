# 16 — Restrições de projeto (pivot: binário único, tudo em memória)

> **Status:** vigente para o desenho. Capturado literalmente de `CAPTURE` C-02…C-07 em 2026-11-03.
> Esta é a **restrição dura** do projeto: tudo em `specs/` que conflite com ela está superado
> (ver →§4). Nada aqui foi deduzido além do que segue na coluna "decorrência".

## 1. As seis restrições (não negociáveis)

| ID | Restrição | Fala de origem |
|---|---|---|
| R1 | **Muito simples de usar em todos os sentidos** | C-02 |
| R2 | **Zero (ou quase nada) de configuração** | C-02 |
| R3 | **Tudo em memória — sem banco de dados** | C-02 |
| R4 | **Quiz é um arquivo YAML, muito simples de editar** | C-02 |
| R5 | **Resultado vai para um arquivo MD, apenas para registro** | C-02 |
| R6 | **Frontend feito para celular, para acessar o quiz** | C-02 |
| R7 | **Todo o projeto empacotado em um único binário** | C-03 |

## 2. Decorências técnicas (o que isso obriga)

| Decorrente de | Consequência | Por quê |
|---|---|---|
| R3 | Estado de execução (sala, jogadores, respostas em andamento) vive na memória do processo | Sem banco, o único lugar disponível é a RAM |
| R3 | **Restart = perda do estado em andamento**; o quiz em si **não** se perde (é arquivo, R4) | RAM não sobrevive ao processo |
| R3 | Não há migrations, ORM, conexão, pool, backup de banco — some uma camada inteira de operação | Não existe schema |
| R4 | O quiz é **entrada de dados do usuário**, editada à mão: precisa de validação com mensagem de erro apontando linha/campo | Erro de digitação é o caso comum, não a exceção |
| R4 | O binário deve poder rodar **sem** nenhum arquivo de config além do YAML | R2 |
| R5 | Resultado é **append** em arquivo MD legível por humano (registro), não datastore consultável | R5 palavra "apenas para registro" |
| R5 | Escrita concorrente (vários jogadores terminando) exige append serializado no processo | Um arquivo, vários writers lógicos |
| R6 | UI mobile-first: jogador no celular é o caminho principal, não o desktop | R6 |
| R7 | Frontend **embutido** no binário (assets compilados dentro) | Binário único não carrega `dist/` ao lado |
| R7 | Sem runtime externo, sem `node_modules`, sem Docker obrigatório | "único binário" |
| R7 | Cross-compile para os alvos desejados (linux/mac/windows) é requisito de build | Distribuição = copiar 1 arquivo |
| R1+R2 | Rodar = executar o binário; acessar = abrir o endereço no celular (QR no terminal) | Menor caminho entre ligar e jogar |

**Consequência de escopo mais forte:** "zero configuração" e "sem banco" eliminam, por construção,
tudo que dependia de conta de usuário e de administração de dados. Autenticação, papéis, gestão de
usuários, migrações e relatórios históricos *não têm onde existir* neste desenho — o registro é o MD.

## 3. O que **continua válido** do draft (não jogar fora)

| Doc | Por que sobrevive |
|---|---|
| `07-scoring` | A fórmula e a tabela de 15 casos independem de banco; o cálculo continua sendo do servidor |
| `09-design-system` | Tokens/componentes mobile-first continuam úteis (o layout do jogador é o principal) |
| `15-glossary` | Vocabulário continua válido (quiz, participante, gabarito…) |
| `11-testing` (forma) | Pirâmide, TDD e catálogo de testes continuam; muda o que é testado (sem Postgres) |
| `10-security` (parcial) | "Não vazar gabarito antes da hora" continua crítico; cai tudo que era auth/upload/CSRF |

## 4. O que cada restrição derruba do draft

| Doc / item do draft | Status | Motivo |
|---|---|---|
| `02-architecture` (Fastify/React/Postgres/Drizzle/1 imagem Docker) | **reescrito** em 2026-11-03 com Go + Vue/Nuxt UI + embed; draft preservado em `specs/archive/` | R3, R7 |
| `04-data-model` (todo o DDL Postgres) | **superado** | R3 |
| `05-api-rest` + `openapi.yaml` (superfície REST com auth, uploads, admin) | **superado no conteúdo, não na ideia**: se houver HTTP, é uma superfície minúscula | R2, R3 |
| `06-realtime-protocol` (handshake com token, 200 jogadores) | **a revisar**: tempo real continua necessário? ⏳ | R3 |
| `03-domain-model` (User, Session, Participant, Answer persistidos) | **superado** na persistência; entidades conceituais sobrevivem | R3 |
| `01-mvp-scope` (relatórios, CSV, admin, upload de imagem, contas) | **superado** | R5, R1, R3 |
| `12-dev-environment` (docker compose, Postgres, migrações) | **superado** | R7 |
| `13-roadmap` (M0…M9 com Postgres) | **a reescrever** | todos |
| ADR-0002 (Postgres), 0003 (1 processo Node), 0004 (estado em memória + durável no banco), 0006 (sessão única), 0007 (apelido único), 0009 (Drizzle), 0012 (sem Redis mas com banco), 0013 (login), 0014 (token de participante) | **revogados** | R2, R3 |
| ADR-0005 (multi_choice all-or-nothing), 0008 (WS nativo), 0011 (pt-BR/i18n), 0015 (scoring) | **mantidos** | independentes de persistência |
| ADR-0001 (licença) | **continua `Proposto`** — único bloqueio aberto | — |

## 5. ⏳ Pendências (não decidir sem o dono do produto)

| # | Pergunta | Por que importa |
|---|---|---|
| ~~P-01~~ | ~~Linguagem do binário~~ | **RESOLVIDA (C-04): Go no servidor, Vue.js + Nuxt UI no frontend** |
| ~~P-02~~ | ~~Como o binário acha o YAML~~ | **RESOLVIDA (C-06): varre o diretório do binário por `*.qqq.yaml`** — vários quizzes coexistem |
| P-03 | Formato do YAML | **PARCIAL (C-10): schema v0 em [`18-quiz-yaml-format.md`](18-quiz-yaml-format.md)**; o dono disse que ainda faltam configurações |
| P-04 | Conteúdo do `.md` de resultado | **PROPOSTO (2026-11-03): layout de 6 blocos em [`19-quiz-lifecycle.md`](19-quiz-lifecycle.md) §3.1** — aguardando aprovação/vetos (Q-01…Q-07) |
| ~~P-05~~ | ~~uma partida por vez ou várias~~ | **RESOLVIDA (C-27): várias partidas podem coexistir** — estado é por quiz (`19` L-7) |
| ~~P-06~~ | ~~tempo real~~ | **RESOLVIDA (C-22/C-30): sim, WebSocket** — lobby, pergunta, placar parcial e final são ao vivo |
| ~~P-07~~ | ~~Um YAML por vez ou lista de quizzes~~ | **RESOLVIDA (C-06): lista de quizzes** (N arquivos no diretório) |
| ~~P-08~~ | ~~onde o MD é gravado~~ | **RESOLVIDA (C-22): `results/` ao lado do binário** (`19` §3) |
| ~~P-09~~ | ~~Alguém precisa de login/host~~ | **RESOLVIDA (C-05): sem contas. Admin = token randômico por boot, na querystring do link impresso no terminal. Jogador = anônimo** |
| P-10 | Imagens nas perguntas? (afeta "simples de editar" e o embed) | ⏳ |
| P-11 | O binário deve **gerar** um `quiz.yaml` de exemplo no primeiro run? | R1/R2 |
| P-12 | Interface para criar/editar o quiz | **PARCIAL (C-07/C-09): existe UI de edição e de criação** (que grava o `.qqq.yaml`). O YAML continua editável à mão |
| P-13 | Forma do frontend: Nuxt em modo SPA (`ssr:false`) ou Vue puro? | **Nuxt UI é módulo do Nuxt** — ver `02-architecture.md` §4 |
| P-14…P-26 | Ban, token em cookie, importação, re-scan, edição com partida rodando, QR, unicidade de apelido, semântica de "parar", template de quiz novo | tabela completa em [`17-server-and-admin.md`](17-server-and-admin.md) §8 |

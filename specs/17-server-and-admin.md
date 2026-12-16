# 17 — Servidor, painel de administração e administração de quiz

> Capturado de `CAPTURE` C-05…C-09 (2026-11-03). Complementa a arquitetura em
> [`02-architecture.md`](02-architecture.md) e obedece às restrições de
> [`16-project-constraints.md`](16-project-constraints.md).
> Onde não houve fala do dono do produto, está marcado `⏳ P-nn` — **não invente**.

## 1. Boot do servidor

| Item | Decisão |
|---|---|
| Ao iniciar | O processo **imprime no output** o link de acesso ao painel de administração |
| Autenticação do painel | **Token randômico gerado a cada inicialização** (novo a cada run) |
| Como o token viaja | **Na querystring do link** impresso |
| Nível de segurança | **Este é o teto aceito**: token na URL é a única proteção do painel (decisão consciente do dono) |
| Persistência do token | **Nenhuma** — reiniciou, token novo; o anterior morre |
| Usuários/contas | **Não existem** — o token *é* a identidade do administrador |

**Decorências obrigatórias (não são features, são consequência):**

| # | Decorência |
|---|---|
| D-01 | O token precisa ser **suficientemente longo e aleatório** (CSPRNG), senão a URL vira adivinhação |
| D-02 | Comparação de token deve ser **constant-time** (sem vazar timing) |
| D-03 | O servidor deve responder com `Referrer-Policy: no-referrer` no painel, para o token não vazar ao clicar em link externo |
| D-04 | O link deve ser impresso **uma única vez por boot**, no stdout, pronto para copiar/colar |
| D-05 | Sem token válido ⇒ painel inacessível (403), inclusive para as rotas de API do admin |
| D-06 | O token não aparece em log de requisição (logar só `token=<redacted>`) |

> **Risco conhecido e aceito:** token em querystring fica no histórico do navegador, em logs de proxy
> e no `Referer`. As decorências acima reduzem o dano; a decisão de segurança (escopo LAN/uso próprio)
> é do dono do produto, registrada aqui para que não seja "descoberta" depois.

### 1.1 Escolha da porta (C-16)

| Item | Decisão | Origem |
|---|---|---|
| Ordem de tentativa | **80** → se indisponível → **8000** → **8001** → … → **8999** | C-16 + C-18 (P-44) |
| Teto da varredura | **8999** (inclusive). Esgotou ⇒ falhar o boot com mensagem clara (`nenhuma porta livre entre 8000 e 8999`) | C-18 (P-44) |
| Critério de "indisponível" | a tentativa de **bind** falhar (porta em uso **ou** sem permissão) | C-16 |
| Endereço de bind | **`0.0.0.0` sempre** — aceita acesso de outros dispositivos na rede | C-17 (P-45) |
| Porta usada | é a que aparece em **todos** os links impressos e no QR/link de compartilhamento | C-16 |
| Forçar porta | **existe flag**: `-p 8080` (curta) ou `--port=8080` (longa) ⇒ pula a varredura e usa **somente** a porta indicada | C-19, C-21 (P-46/P-48) |
| Porta forçada ocupada/sem permissão | **falha o boot com erro explícito** — não cai na varredura (a flag é intenção declarada) | C-20 (P-47) |

**Decorências:**

| # | Decorência |
|---|---|
| D-16 | **Tentar bind e reagir ao erro** — nunca "testar se está livre e depois fazer bind" (TOCTOU: entre o teste e o bind alguém pode tomar a porta) |
| D-17 | Erro de **permissão** (porta 80 sem root/capability em Linux/macOS) conta como indisponível ⇒ cai para 8000. Não falhar o boot por isso |
| D-18 | A **porta efetiva** precisa entrar no link do admin impresso, no link de compartilhamento e no QR — jamais imprimir `:80` fixo |
| D-19 | No Windows, porta 80 é frequentemente ocupada por IIS/`http.sys`; o fallback é o caminho normal, não a exceção |
| D-20 | O boot deve **imprimir a porta escolhida** de forma explícita (ex.: `porta 8000 (80 ocupada)`), para o humano entender por que não é 80 |

| # | Decorência |
|---|---|
| D-21 | Como o bind é `0.0.0.0`, o link impresso usa o **IP da LAN** (ex.: `http://192.168.1.10:8000/admin?token=…`), nunca `localhost` — decorrência direta de C-17, sem a qual o celular não alcança o servidor. Se houver mais de uma interface, imprimir a principal (e, se barato, listar as demais) |
| D-22 | A varredura tem **teto** (8999): implementar como laço limitado, com erro final explícito — nunca laço infinito |
| D-23 | A flag é **opcional** e não quebra "zero config": sem ela, o comportamento é o automático de cima |
| D-24 | A porta escolhida precisa ser conhecida por quem gera o QR (o QR nasce com a porta real, não com a 80 fixa) |
| D-25 | `-p` e `--port` são a **mesma opção** (aceitar as duas formas); valor inválido (não numérico, 0, > 65535) ⇒ erro de uso com a faixa válida, sem tentar nada |
| D-26 | Falha por porta forçada ocupada deve dizer **qual** porta falhou e que a varredura foi desativada pela flag (evita a dúvida "por que não subiu na 8000?") |

Sem pendências nesta seção. Env var para porta **não** foi pedida; se aparecer, vira entrada nova.

## 2. Descoberta de quizzes

| Item | Decisão |
|---|---|
| Diretório varrido | **O mesmo diretório do binário** |
| Padrão de arquivo | **`<algum nome>.qqq.yaml`** (ex.: `historia-do-brasil.qqq.yaml`) |
| Quantidade | Vários quizzes coexistindo (é uma **lista**, não um arquivo único) |
| Escrita desses arquivos | O app **importa** e **cria** nesse diretório (ver §4 e §5) |
| Parse | YAML validado; arquivo inválido não derruba o servidor — vira item com erro na lista |
| Identidade | cada quiz carregado recebe um **id inteiro positivo de 4 dígitos** (1000–9999), aleatório e único entre os carregados, **só em memória** (`18` §2.4) |
| Identificador na URL | **o id** (não o nome do arquivo): `/q/1234` |
| Consequência | reiniciar o servidor **invalida link/QR** já compartilhado (novo id) — ver `18` P-41 |

**Decorências:**

| # | Decorência |
|---|---|
| D-07 | O `<algum nome>` do arquivo precisa ser seguro em URL (kebab-case), **se** ele for o identificador da URL — ver P-38: o id numérico pode ser o identificador real |
| D-08 | O escaneamento deve ser tolerante: 1 YAML quebrado não pode impedir os outros de rodar |
| D-09 | A lista precisa mostrar o **erro de validação** do arquivo inválido (não esconder) |

`⏳ P-19` — a varredura é **só no boot** ou há re-escaneamento (ao abrir a lista / watcher de diretório)?

## 3. Painel de administração — tela 1: lista de quizzes

Funcionalidade pedida: **visualizar todos os quizzes disponíveis para rodar, com opção de entrar na
administração de um quiz específico**.

| Elemento | Conteúdo |
|---|---|
| Lista | cada `<nome>.qqq.yaml` encontrado: nome do quiz, **id/código**, nº de perguntas, status do arquivo (pronto / com erro), **estado** (`loaded` / `enabled` / `running` / `finished` — ver `19` §1) |
| Ação `Visualizar` | abre a tela **somente leitura** do quiz (perguntas, gabarito, config) — D-27 |
| Ação primária | **Entrar na administração** daquele quiz |
| Global | **[Importar quiz]** · **[Criar novo quiz]** (ver §4 e §5) |

`⏳ P-20` — o que é mostrado quando o diretório não tem nenhum `.qqq.yaml`? (proposta: estado vazio com
os dois botões e a explicação do padrão de nome)

## 4. Administração de um quiz — tela 2

Tudo abaixo é por quiz. Origem: C-07.

| # | Funcionalidade | Comportamento esperado | Pendência |
|---|---|---|---|
| A1 | **Editar o quiz** | alterar perguntas/alternativas/gabarito; grava de volta no `<nome>.qqq.yaml` | ⏳ P-21: editar enquanto roda? (proposta: só com o quiz parado) · ⏳ P-22: backup do arquivo antes de gravar? |
| A2 | **Compartilhar quiz** | link de entrada + **QR code** + o **código do quiz em destaque na tela** (o id de 4 dígitos, para a turma digitar) — C-15 | ⏳ P-23: o link vale antes de iniciar? (proposta: aponta para a sala e mostra "aguardando início") |
| A3 | **Lista de usuários conectados** | nomes por **ordem de chegada** (mesma lista que o lobby do jogador mostra, `20` §3) | ⏳ P-56: nome duplicado permitido? |
| A4 | **Remover / banir usuário** | remover da partida; banir impede novo acesso | ⏳ P-14: ban é por quiz ou global? sobrevive a reinício do servidor? (memória ⇒ provavelmente não) |
| A5 | **Iniciar / parar o quiz** | `habilitar` → recebe jogadores; `iniciar` → começa (com ≥1 jogador); `finalizar` → grava o resultado e desabilita. Máquina de estados completa em [`19-quiz-lifecycle.md`](19-quiz-lifecycle.md) | ⏳ P-51/P-54 |
| A6 | **Visualizador de resultados** | **prévia do placar ao vivo** durante o quiz + placar final; no fim a partida grava `results/<nome>.qqq.YYYYMMDD-HHIISS.md` (`19` §3) | ⏳ P-20b: mostra também resultados de execuções anteriores (lendo MD)? |

## 5. Importar quiz (ação C-08)

| Item | Decisão |
|---|---|
| O que é | trazer um arquivo de quiz existente **para o diretório do binário**, passando a aparecer na lista |
| Formato aceito | `.qqq.yaml` (mesmo schema de §2) |

`⏳ P-17` — a importação é **(a)** upload de arquivo pela UI, **(b)** colar o conteúdo YAML numa
caixa de texto, ou **(c)** apontar um caminho no disco? (as três cabem em "zero config"; só uma vira
o contrato)
Decorência em qualquer caso: D-08 (validação antes de gravar) + não sobrescrever arquivo existente
sem confirmar.

## 6. Criar novo quiz (ação C-09)

| Item | Decisão |
|---|---|
| O que é | criar um quiz do zero pela UI e salvar como **`<nome>.qqq.yaml`** no diretório do binário |
| Consequência | **existe UI de edição de quiz** → responde parcialmente `P-12`: o YAML **não** é a única forma de criar |

`⏳ P-03` é pré-requisito: sem o schema do YAML não há como desenhar o formulário.
**Decidido (2026-12-16):** tela própria `/admin/novo` com o mesmo formulário da edição (`QuizForm`). Começa com os defaults de `21` V-06 e **uma pergunta em branco** (P-26). Ao criar: `POST` com o nome (cria o arquivo) e depois `PUT` com o conteúdo do formulário; sem novo contrato de API. Se o `PUT` falhar, o quiz já existe e a tela oferece abri-lo para corrigir. Ao concluir, abre o quiz na aba **Editar** (`?tab=editar`).

## 7. Superfície HTTP proposta (a validar — nomes podem mudar)

| Método | Rota | Tela/ação | Auth |
|---|---|---|---|
| GET | `/admin?token=…` | lista de quizzes (§3) | token |
| GET | `/admin/q/{id}?token=…` | administração do quiz (§4) — `{id}` = inteiro 1000–9999 | token |
| POST | `/admin/q/{id}/start` · `/stop` | A5 | token |
| POST | `/admin/q/{id}/users/{userId}/kick` · `/ban` | A3/A4 | token |
| GET | `/admin/q/{id}/results` | A6 | token |
| POST | `/admin/import` | §5 | token |
| POST | `/admin/quizzes` | §6 | token |
| PUT | `/admin/q/{id}` | A1 (grava o YAML) | token |
| GET | `/q/{id}` | entrada do jogador (link/QR de A2) — `{id}` inteiro | pública |
| GET | `/` | **tela de entrada por código**: campo numérico de 4 dígitos → resolve e vai para `/q/{id}` (C-15) | pública |

> Proposta de forma, não decisão. O que **é** decisão: o painel inteiro atrás do token; a área do
> jogador é pública.

## 8. Novas pendências abertas

| # | Questão | Impacto |
|---|---|---|
| P-14 | ban: por quiz ou global? persiste até reiniciar? | estado em memória |
| P-15 | token aceito em cookie após a primeira visita, ou sempre na URL? | UX do admin (navegação sem token em cada link) |
| P-17 | forma da importação: upload / colar YAML / caminho | contrato HTTP |
| P-19 | varredura do diretório: boot-only ou re-scan | lista sempre atualizada |
| P-20 | estado vazio do diretório | UX |
| P-20b | visualizador de resultados lê MD antigos? | escopo de R5 |
| P-21 | editar quiz com partida em andamento? | consistência |
| P-22 | backup do `.qqq.yaml` antes de gravar? | segurança do dado do usuário |
| P-23 | link de compartilhamento antes de iniciar a partida | UX do jogador |
| P-24 | identificação/unicidade do jogador | lista de conectados |
| P-25 | "parar" = encerrar (grava MD) ou pausar | semântica do resultado — ver `19` P-51 |
| P-26 | quiz novo nasce vazio ou de template | UX de criação |
| P-42 | A entrada por código é a **raiz** (`/`) ou uma tela separada? Erro de código inexistente: mensagem inline ou tela dedicada? | UX do jogador (celular) |
| P-43 | Onde o código aparece na tela: só no painel de admin/compartilhamento, ou também numa tela "projetor" com fonte grande para o telão? | ⏳ o dono disse "aparece na tela"; falta dizer **qual** tela |
| ~~P-44~~ | ~~limite da varredura~~ | **RESOLVIDA (C-18): até 8999; esgotou ⇒ erro no boot** |
| ~~P-45~~ | ~~bind `0.0.0.0` ou `127.0.0.1`~~ | **RESOLVIDA (C-17): `0.0.0.0` sempre** ⇒ links com IP da LAN (D-21) |
| ~~P-46~~ | ~~flag para forçar porta~~ | **RESOLVIDA (C-19): sim, existe** |
| ~~P-47~~ | ~~porta forçada ocupada~~ | **RESOLVIDA (C-20): falha o boot** |
| ~~P-48~~ | ~~forma da flag~~ | **RESOLVIDA (C-21): `-p 80` ou `--port=80`** |

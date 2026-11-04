# 19 — Ciclo de vida do quiz e fluxo do administrador

> Capturado de `CAPTURE` C-22 (2026-11-03). Descreve **estados do quiz** e a sequência que o
> administrador executa. Complementa [`17-server-and-admin.md`](17-server-and-admin.md) (telas e rotas)
> e [`18-quiz-yaml-format.md`](18-quiz-yaml-format.md) (arquivo e id).

## 1. Estados do quiz

| Estado | Significado | Jogador consegue entrar? | Como chega aqui |
|---|---|---|---|
| `loaded` (desabilitado) | quiz carregado do diretório, ainda **não liberado** | **NÃO** — mesmo sabendo o id | boot / importação / criação / fim de uma partida |
| `enabled` (habilitado) | liberado para **receber jogadores** (lobby aberto) | **SIM** | admin habilita após revisar |
| `running` (em andamento) | quiz começou; perguntas em curso | depende de `allowLateJoin` | admin inicia com os jogadores já conectados |
| `finished` (finalizado) | acabou, placar fechado, resultado gravado | **NÃO** | última pergunta respondida + placar finalizado |

```
        boot / importar / criar
                 │
                 ▼
            [loaded]  ◄──────────────┐
                 │ habilitar        │ finalizar (automático)
                 ▼                  │
            [enabled] ──iniciar──► [running] ──última pergunta──► [finished]
                 │                      │
                 └──── desabilitar ─────┘  (volta para loaded)
```

**Invariantes:**

| ID | Invariante |
|---|---|
| L-1 | Quiz em `loaded` ou `finished` é **inacessível ao jogador**, mesmo com o id correto — a rota pública responde como "não disponível", nunca com dados do quiz |
| L-2 | Só é possível **habilitar** um quiz que está em `loaded` |
| L-3 | Só é possível **iniciar** um quiz `enabled` — e o admin decide quando, não há início automático |
| L-4 | Ao iniciar, os jogadores já conectados no lobby são os participantes da partida |
| L-5 | Ao finalizar, o quiz volta para `loaded` (desabilitado) **e** o resultado é gravado em disco (§3) |
| L-6 | `finished` e `loaded` são estados **distintos**: o resultado acabou de ser gravado em `finished`; depois o quiz retorna a `loaded` para poder ser habilitado de novo |
| L-7 | **Vários quizzes podem estar `enabled`/`running` ao mesmo tempo** — o estado é **por quiz**, nunca global | C-27 (P-53) |
| L-8 | Depois de `finished` → `loaded`, o quiz pode ser **habilitado de novo** e rodar outra vez, gerando **outro arquivo** de resultado | C-26 (P-52) |
| L-9 | A finalização acontece por **duas vias**: automática (ao terminar a última pergunta + placar) **ou** manual (admin finaliza a qualquer momento) | C-28 (P-54) |
| L-10 | Finalizar no meio **grava resultado parcial** — nunca "não grava nada" | C-25 (P-51) |

## 2. Fluxo do administrador (sequência canônica)

```
1. Inicia o servidor
   └─ o output traz o link do painel (token na querystring) — `17` §1
2. Abre o painel pelo link
3. Escolhe UMA das entradas:
   (a) importar um quiz existente     → `17` §5
   (b) criar um quiz novo             → `17` §6
   (c) entrar na tela de VISUALIZAÇÃO do quiz (somente leitura)
4. Revisa: perguntas, respostas (gabarito) e configurações
   └─ se estiver de acordo, **HABILITA** o quiz para receber jogadores
5. Jogadores entram (código/QR/link) e aparecem online
6. Com todos os jogadores online, o administrador **INICIA** o quiz
7. Durante o quiz: o administrador vê uma **prévia do placar** conforme as respostas chegam
8. Após a última pergunta e o placar final, o quiz é **FINALIZADO**:
   └─ é desabilitado e o resultado é escrito em `results/<nome do quiz>.qqq.YYYYMMDD-HHIISS.md`
```

**Decorências:**

| # | Decorência |
|---|---|
| D-27 | "Visualização" é uma tela **read-only**: mostra perguntas, gabarito, config e estado, sem editar nada |
| D-28 | A habilitação é um **ato explícito** do admin (não há "auto-habilitar ao importar") — é o gate de revisão |
| D-29 | Enquanto `enabled`, o código/QR do quiz **precisa** estar visível no painel (é o que o admin mostra para a turma) |
| D-30 | O botão "[Iniciar]" só faz sentido com ≥ 1 jogador conectado; a UI precisa indicar isso (estado desabilitado + motivo) |
| D-31 | A prévia de placar do admin é **ao vivo** enquanto o quiz roda (posição/pontos), e é o mesmo dado que o placar finaliza |
| D-32 | Finalizar **grava o arquivo antes** de marcar `finished` na UI; se a gravação falhar, o admin precisa ver o erro (não fingir sucesso) |
| D-33 | O jogador, ao tentar entrar num quiz desabilitado, recebe a mesma resposta de "código não encontrado" (D-15) — não confirma a existência do quiz |

## 3. Arquivo de resultado

| Item | Decisão | Origem |
|---|---|---|
| Diretório | **`results/`** (relativo ao diretório do binário, como os quizzes) | C-22 |
| Nome | **`<nome do quiz>.qqq.YYYYMMDD-HHIISS.md`** | C-22 |
| `<nome do quiz>` | **nome do arquivo** do quiz, sem o sufixo `.qqq.yaml` (`historia-do-brasil.qqq.yaml` → `historia-do-brasil`) — **não** o campo `name:` | C-23 (P-49) |
| Exemplo | `results/historia-do-brasil.qqq.20261103-221500.md` | — |
| Timestamp | **fuso local da máquina** (`YYYYMMDD-HHIISS`), não UTC | C-24 (P-50) |
| Momento da escrita | **ao finalizar** — seja automático (última pergunta + placar) ou manual (admin encerra antes) | C-22, C-28 |
| Partida encerrada no meio | **grava o parcial** (perguntas pendentes aparecem como não respondidas) | C-25 (P-51) |
| Marca de parcial | **no nome do arquivo**: sufixo **`-PARCIAL`** antes da extensão — `results/historia-do-brasil.qqq.20261103-221500-PARCIAL.md`. Partida completa **não** leva sufixo | C-29 (P-55) |
| Nova partida do mesmo quiz | gera **outro arquivo** (timestamp diferente) | C-26 (P-52) |
| Quem aparece | **todos os que entraram na partida** — inclusive quem desconectou no meio ou foi banido (`20` D-59/D-60) | C-41 |
| Conteúdo | ver **§3.1** (proposta) | P-04 |

**Decorências:**

| # | Decorência |
|---|---|
| D-34 | `<nome do quiz>` precisa ser **saneado para filesystem** (sem `/`, `\`, `:`, `*`, `?`, `"`, `<`, `>`, `|`, sem control chars, sem espaços problemáticos) — o nome vem do arquivo/`name:`, não é dado confiável |
| D-35 | Verificar/criar `results/` na hora de gravar (ou no boot), com erro claro se não houver permissão de escrita |
| D-36 | `YYYYMMDD-HHIISS` usa o **fuso local da máquina** salvo decisão contrária (P-50) — o nome existe para o humano reconhecer a sessão |
| D-37 | Nome de arquivo repetido (duas partidas no mesmo segundo) não pode sobrescrever: sufixo `-2`, `-3`… |
| D-38 | O resultado **precisa indicar se é completo ou parcial** — o sinal canônico é o **sufixo `-PARCIAL` no nome** (C-29); sem isso, um parcial é indistinguível de um quiz que ninguém respondeu |
| D-43 | Nome canônico dos dois casos: completo `…QQQ.YYYYMMDD-HHIISS.md` · parcial `…QQQ.YYYYMMDD-HHIISS-PARCIAL.md`. Um teste de nome (ou um `glob`) precisa conseguir separar os dois |
| D-44 | O sufixo `-PARCIAL` fica **antes** de `.md` (nunca depois) — senão vira extensão e o arquivo deixa de ser Markdown |
| D-45 | Regra de desambiguação de nome repetido (D-37) aplica-se **depois** do sufixo: `…-PARCIAL-2.md`, nunca `…-2-PARCIAL.md` |
| D-39 | Estado por quiz ⇒ mapa concorrente com **mutex**; nunca uma variável global "quiz atual" (dois quizzes podem rodar juntos) |
| D-40 | O placar/contadores são **por quiz**; nenhum handler pode assumir "o quiz em andamento" |
| D-41 | Reabilitar após finalizar cria estado novo limpo (jogadores, respostas, placar) — nenhum resíduo da partida anterior, exceto o arquivo em disco |
| D-42 | Finalização automática e manual podem competir (admin clica "finalizar" no instante em que a última pergunta fecha): a operação deve ser **idempotente** — grava **um** arquivo, não dois |
| D-59 | O resultado lista **todos os participantes da partida** (C-41) ⇒ snapshot vem do registro de participantes; o estado de presença entra apenas como **informação** (⏳ P-68), nunca como filtro |

## 3.1 Conteúdo do `.md` — **proposta** (P-04)

Princípios: **legível por humano em 10 segundos**, ordenado do resumo para o detalhe, sem depender
de ferramenta. Markdown puro, UTF-8, quebras LF. Único símbolo gráfico permitido: **✅** marcando a
alternativa correta; `—` para "não respondeu" (G-09: emoji decorativo é proibido).

### Estrutura (6 blocos, sempre nesta ordem)

| # | Bloco | Conteúdo |
|---|---|---|
| 1 | Título | `# Resultado — <name do quiz>` |
| 2 | Identificação | quiz (arquivo + id), partida (completa/parcial), início, fim, duração, jogadores, perguntas |
| 3 | Configuração | os `config` da sessão (congelados) — explica por que os pontos são o que são |
| 4 | Ranking final | posição, jogador, pontos, acertos, tempo, estado (conectado/desconectado/removido) |
| 5 | Por pergunta | enunciado, resposta correta, contagem por alternativa, % de acerto, tempo médio |
| 6 | Critérios | como o ranking foi ordenado (transparência) |

### Exemplo completo (números reais, gerados pela fórmula de `07`)

`results/capitais.qqq.20261103-221500.md`

```markdown
# Resultado — Capitais do mundo

| Campo | Valor |
|---|---|
| Quiz | `capitais.qqq.yaml` (id 4821) |
| Partida | completa |
| Início | 03/11/2026 22:15:00 |
| Fim | 03/11/2026 22:16:42 |
| Duração | 1 min 42 s |
| Jogadores | 4 |
| Perguntas | 3 |

## Configuração

`speedScoring=true` · `questionTime=30s` · `randomizeQuestions=false` · `randomizeChoices=true` ·
`showLeaderboard=true` · `allowLateJoin=false` · `lockOnFirstTap=false`

## Ranking final

| # | Jogador | Pontos | Acertos | Tempo (acertos) | Estado |
|---|---|---:|---:|---:|---|
| 1 | Ana | 3050 | 3/3 | 15,0 s | conectado |
| 2 | Diego | 1950 | 2/3 | 9,0 s | desconectado |
| 3 | Bruno | 1767 | 2/3 | 14,0 s | conectado |
| 4 | Carla | 1700 | 2/3 | 24,0 s | conectado |

## Perguntas

### 1. Qual é a capital da França?

Resposta correta: **Paris** · Acertos: 3 de 4 (75%) · Tempo médio: 5,5 s

| Alternativa | Escolhas | % |
|---|---:|---:|
| **Paris** ✅ | 3 | 75% |
| Londres | 1 | 25% |
| Berlim | 0 | 0% |
| Madrid | 0 | 0% |

### 2. Qual destas cidades fica na Austrália?

Resposta correta: **Sydney** · Acertos: 3 de 4 (75%) · Tempo médio: 5,0 s

| Alternativa | Escolhas | % |
|---|---:|---:|
| **Sydney** ✅ | 3 | 75% |
| Toronto | 1 | 25% |
| Auckland | 0 | 0% |
| Cidade do Cabo | 0 | 0% |

### 3. Qual é a capital do Canadá?

Resposta correta: **Ottawa** · Acertos: 3 de 3 (100%) · Tempo médio: 8,0 s

| Alternativa | Escolhas | % |
|---|---:|---:|
| Toronto | 0 | 0% |
| **Ottawa** ✅ | 3 | 100% |
| Vancouver | 0 | 0% |
| Montreal | 0 | 0% |

## Critérios

Ranking por **pontos** (desc), desempate por **tempo somado das respostas corretas** (asc), depois
por **ordem de entrada** na sala. Pontuação conforme `specs/07`: acerto vale
`basePoints × (1 − 0,5 × tempo/limite)` + bônus de sequência (até +300); erro vale 0.
```

### Parcial (partida interrompida)

Diferenças obrigatórias em relação ao completo:

| Item | Parcial |
|---|---|
| Nome do arquivo | `…-PARCIAL.md` (C-29) |
| Linha `Partida` | `parcial — interrompida na pergunta 2 de 5` |
| Perguntas não jogadas | **não** aparecem na seção "Perguntas" |
| Ranking | só com os pontos efetivamente conquistados até a interrupção |

### Regras de geração

| # | Regra |
|---|---|
| G-01 | Escapar `|` em nomes/enunciados (trocar por `\|`), senão a tabela quebra |
| G-02 | Jogador sem nenhuma resposta aparece no ranking com 0 ponto e `Tempo —` |
| G-03 | Questão sem respostas: tabela com todas as contagens em 0 e `Tempo médio: —` (não omitir) |
| G-04 | Percentuais com **1 casa** quando não inteiros; `0%`/`100%` sem decimal |
| G-05 | Ordem das alternativas = ordem de exibição da sessão (respeita `randomizeChoices`) |
| G-06 | `Estado`: `conectado` / `desconectado` / `removido` (P-68) |
| G-07 | O arquivo é **append-free**: escrito uma vez, no fim; nunca reescrito depois |
| G-08 | Nenhum dado sensível: nada de IP, cookie ou token — só nome escolhido pelo jogador |

### Decisões que tomei nesta proposta (vetáveis)

| # | Escolha | Alternativa |
|---|---|---|
| Q-01 | Incluir **id do quiz** e nome do arquivo | omitir o id (ele muda a cada boot) |
| Q-02 | Coluna **Tempo (acertos)** | só a coluna de pontos |
| Q-03 | Coluna **Estado** por jogador | omitir (só a lista) |
| Q-04 | Contagem **por alternativa com %** em tabela | inline em uma linha de texto |
| Q-05 | Bloco **Configuração** no topo | omitir a config |
| Q-06 | Marcar a correta com **negrito + ✅** | só negrito, ou `← correta` (se não quiser símbolo) |
| Q-07 | Bloco final de **Critérios** | omitir (fica implícito) |

## 4. Pendências deste doc

| # | Questão | Impacto |
|---|---|---|
| P-04 | Formato/conteúdo do `.md` de resultado | é o entregável de registro (R5) |
| ~~P-49~~ | ~~origem do `<nome do quiz>`~~ | **RESOLVIDA (C-23): nome do arquivo, sem `.qqq.yaml`** |
| ~~P-50~~ | ~~fuso do timestamp~~ | **RESOLVIDA (C-24): local** |
| ~~P-51~~ | ~~finalizar no meio~~ | **RESOLVIDA (C-25): grava o parcial** (marcado como parcial — D-38) |
| ~~P-52~~ | ~~reabilitar após finalizar~~ | **RESOLVIDA (C-26): sim, pode rodar de novo com novo arquivo** |
| ~~P-53~~ | ~~vários quizzes ao mesmo tempo~~ | **RESOLVIDA (C-27): pode acontecer** ⇒ estado por quiz (D-39/D-40) |
| ~~P-54~~ | ~~quem finaliza~~ | **RESOLVIDA (C-28): os dois — automático no fim e manual a qualquer momento** |
| ~~P-55~~ | ~~onde marcar o parcial~~ | **RESOLVIDA (C-29): no nome do arquivo, sufixo `-PARCIAL`** |

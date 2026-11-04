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
| Conteúdo | ⏳ **P-04** — ainda não definido (tabela? cabeçalho? por pergunta?) | — |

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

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

| Item | Decisão |
|---|---|
| Diretório | **`results/`** |
| Nome | **`<nome do quiz>.qqq.YYYYMMDD-HHIISS.md`** |
| Exemplo | `historia-do-brasil.qqq.20261103-221500.md` |
| Momento da escrita | **ao finalizar** a partida (última pergunta + placar final) |
| Formato do conteúdo | ⏳ **P-04** — ainda não definido (tabela? cabeçalho? por pergunta?) |

**Decorências:**

| # | Decorência |
|---|---|
| D-34 | `<nome do quiz>` precisa ser **saneado para filesystem** (sem `/`, `\`, `:`, `*`, `?`, `"`, `<`, `>`, `|`, sem control chars, sem espaços problemáticos) — o nome vem do arquivo/`name:`, não é dado confiável |
| D-35 | Verificar/criar `results/` na hora de gravar (ou no boot), com erro claro se não houver permissão de escrita |
| D-36 | `YYYYMMDD-HHIISS` usa o **fuso local da máquina** salvo decisão contrária (P-50) — o nome existe para o humano reconhecer a sessão |
| D-37 | Nome de arquivo repetido (duas partidas no mesmo segundo) não pode sobrescrever: sufixo `-2`, `-3`… |

## 4. Pendências deste doc

| # | Questão | Impacto |
|---|---|---|
| P-04 | Formato/conteúdo do `.md` de resultado | é o entregável de registro (R5) |
| P-49 | `<nome do quiz>` vem do **nome do arquivo** (`historia.qqq.yaml` → `historia`) ou do campo `name:`? | nome do resultado e saneamento |
| P-50 | Timestamp em **fuso local** ou UTC? | nome do arquivo |
| P-51 | Finalizar **antes** da última pergunta (admin aperta "parar") grava resultado parcial, nada, ou arquivo marcado como incompleto? | liga com P-25 |
| P-52 | Depois de `finished`, o quiz pode ser **reabilitado** e rodar de novo (novo arquivo de resultado)? | ciclo de reuso |
| P-53 | Vários quizzes podem estar `enabled`/`running` **ao mesmo tempo**? | estado concorrente (ligado a P-05) |
| P-54 | Quem dispara a finalização: o **admin** ou automaticamente na última pergunta? (a fala diz "após todas as perguntas... o quiz é finalizado", sem dizer por quem) | UX do último passo |

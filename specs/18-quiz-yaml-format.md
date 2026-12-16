# 18 — Formato do arquivo de quiz (`.qqq.yaml`)

> **Status:** v0 — esqueleto definido a partir do exemplo real do dono do produto (C-10, 2026-11-03).
> O dono declarou explicitamente: *"ainda não sei todas as possíveis configurações; falaremos disso
> depois."* Ou seja: **este schema é incompleto por decisão, não por esquecimento.** O que está na
> §2 é obrigatório; o que está na §5 é lacuna declarada.
>
> Arquivo de referência para testes: [`reference/quiz.sample.qqq.yaml`](reference/quiz.sample.qqq.yaml)
> (cópia literal do exemplo do dono).

## 1. Exemplo normativo (literal)

```yaml
name: Nome do quiz
config:
  randomizeQuestions: true
  randomizeChoices: true
  showLeaderboard: true
  allowLateJoin: false
  speedScoring: true
  questionTime: 30s
questions:
  - prompt: Qual é a capital da França?
    correct: 0
    choices:
      - Paris
      - Londres
      - Berlim
      - Madrid
```

## 2. Schema v0 (o que já está decidido)

### 2.1 Raiz

| Campo | Tipo | Obrigatório | Regra |
|---|---|---|---|
| `name` | string | sim | nome exibido do quiz |
| `config` | object | sim (no exemplo) | ver §2.2 |
| `questions` | array | sim | ≥ 1 item; ver §2.3 |

> **Não existe campo de id no arquivo.** A identidade interna do quiz é atribuída pelo servidor ao
> carregar o arquivo — ver §2.4.

### 2.2 `config`

| Campo | Tipo | Exemplo | Semântica |
|---|---|---|---|
| `randomizeQuestions` | bool | `true` | embaralha a ordem das perguntas no início da partida |
| `randomizeChoices` | bool | `true` | embaralha a ordem das alternativas **na visão do jogador** |
| `showLeaderboard` | bool | `true` | **se `false`, o jogador NÃO vê placar** (nem parcial, nem posição) — C-34. As contagens por opção continuam aparecendo (`20` D-56) |
| `lockOnFirstTap` ⏳ nome (P-65) | bool | — | se `true`, o **primeiro toque** na alternativa trava a resposta (não pode trocar). Default = **false** (pode trocar até fechar) — C-32 |
| `allowLateJoin` | bool | `false` | permite entrar depois que a partida começou |
| `speedScoring` | bool | `true` | ativa bônus por velocidade na pontuação (ver [`07-scoring`](07-scoring.md)) |
| `questionTime` | duração | `30s` | tempo por pergunta; formato de `time.ParseDuration` do Go (`30s`, `1m`, `45s`) |
| `leaderboardTime` | duração | `8s` | tempo que o **parcial com placar** fica na tela antes de a **próxima pergunta abrir sozinha**. Padrão `0s` = manual (o apresentador clica “Próxima”). Só tem efeito com `showLeaderboard: true`. Mesma sintaxe de `questionTime`; `0s` é válido (ADR-0105) |

### 2.3 `questions[]`

| Campo | Tipo | Exemplo | Semântica |
|---|---|---|---|
| `prompt` | string | `"Qual é a capital da França?"` | enunciado |
| `correct` | int | `0` | **índice 0-based** da alternativa correta dentro de `choices` |
| `choices` | array de **string** | `["Paris", …]` | alternativas, na ordem de exibição (sujeitas a `randomizeChoices`) |

### 2.4 Identidade interna do quiz (C-11)

| Item | Decisão | Origem |
|---|---|---|
| ID do quiz | **inteiro positivo de 4 dígitos**, gerado aleatoriamente | C-11 |
| Faixa | **1000…9999** (9000 valores; `0xxx` **não** existe) | C-13 (P-39) |
| Escopo | **interno** — não é campo do `.qqq.yaml` | C-11 |
| Persistência | **nenhuma: só memória** — o id é sorteado a cada boot | C-12 (P-37) |
| Uso | **é o identificador na URL** (substitui o nome do arquivo): `/q/1234` | C-13 (P-38) |
| Unicidade | única entre os quizzes carregados ⇒ **colisão exige nova tentativa** | C-11 |

> ⚠️ **Consequência aceita, escrita para não ser surpresa:** como o id é sorteado a cada boot **e** é
> o que aparece na URL, **links e QR codes compartilhados deixam de funcionar quando o servidor
> reinicia** — o quiz continua existindo (é arquivo), mas com outro número. Ver **P-41** para a
> alternativa, caso isso incomode.

**Decorências:**

| # | Decorência |
|---|---|
| D-10 | A geração sorteia e **repete até não colidir** com um ID já em uso; se o espaço esgotar (≥ 9000 quizzes), falhar com mensagem clara — não sobrescrever |
| D-11 | O ID **não** pode depender do nome do arquivo: renomear o `.qqq.yaml` não deve (em princípio) mudar a identidade ⏳ P-37 |
| D-12 | O sorteio deve usar `crypto/rand` (mesmo critério do token do admin), não `math/rand` sem seed |
| D-13 | Se o ID for usado em URL, ele precisa ser validado como inteiro na entrada do handler (nada de `strconv.Atoi` sem checagem de erro) |
| D-14 | Como o ID é **exibido na tela** (C-15), o jogador precisa poder **digitá-lo** para entrar ⇒ existe uma tela/fluxo de digitação de código, e o servidor resolve `código → quiz` |
| D-15 | Código digitado inexistente ⇒ resposta genérica ("código não encontrado"), **sem** listar códigos válidos nem sugerir próximos — o espaço é pequeno (9000) e enumerável |

**Probabilidade de colisão (só para dimensionar o retry, não é bug):**

| Quizzes carregados | P(≥1 colisão) com 9000 valores |
|---|---|
| 3 | 0,03% |
| 10 | 0,5% |
| 50 | 12,7% |
| 100 | 42,4% |
| 200 | 89,2% |

Ou seja: com poucos quizzes o retry quase nunca dispara; com dezenas, dispara com frequência — logo
**o retry não é opcional** (D-10).

## 3. Consequências semânticas (importantes para implementar)

| # | Consequência | Por quê |
|---|---|---|
| S-01 | **`correct` é índice, não texto.** O gabarito é posicional | o exemplo usa `correct: 0` sobre uma lista de strings |
| S-02 | Como `randomizeChoices` embaralha a exibição, o servidor **precisa guardar o mapa** `índice exibido → índice original` | senão o índice do gabarito aponta para outra alternativa depois do shuffle |
| S-03 | A alternativa trafega para o jogador **sem identidade própria de texto-correto**: o cliente nunca recebe qual é a correta antes da revelação | herança de `07`/`10` (não vazar gabarito) |
| S-04 | **Pergunta não tem `id`** ⇒ a identidade da pergunta é **posicional** (índice na ordem sorteada da partida) | o YAML não traz id |
| S-05 | `correct` fora do range de `choices` ⇒ o quiz é **inválido** (erro de validação, não crash) | índice numérico é o erro de digitação mais provável |
| S-06 | `questionTime` é **duração de texto**, convertida uma vez no parse | formato Go `30s`/`1m` |
| S-07 | `correct` é **um único índice** ⇒ o schema v0 só expressa **uma resposta correta** | múltipla escolha com N corretas não é representável hoje (→ P-27) |
| S-08 | Quem edita o YAML à mão é o caso normal ⇒ mensagens de erro devem citar **campo e posição** (`questions[2].correct: 7 fora do intervalo (0..3)`) | R4/R1 |

## 4. Validação mínima (v0) — o que já dá para afirmar

| ID | Regra | Erro esperado |
|---|---|---|
| V-01 | `name` presente e não vazio | `name: obrigatório` |
| V-02 | `questions` tem ≥ 1 pergunta | `questions: precisa de ao menos 1 pergunta` |
| V-03 | `prompt` não vazio em toda pergunta | `questions[i].prompt: obrigatório` |
| V-04 | `choices` com ≥ 2 alternativas | `questions[i].choices: mínimo de 2` |
| V-05 | `correct` é inteiro **dentro** de `[0, len(choices)-1]` | `questions[i].correct: fora do intervalo (0..n-1)` |
| V-06 | `questionTime` parseável como duração e > 0 | `config.questionTime: duração inválida` |
| V-07 | Um arquivo inválido **não derruba o servidor**: aparece na lista com o erro | D-08/D-09 (`17` §2) |
| V-08 | `name` com no máximo **120** caracteres | `name: máximo de 120 caracteres` |
| V-09 | `prompt` com no máximo **300** caracteres | `questions[i].prompt: máximo de 300 caracteres` |
| V-10 | Alternativa **não vazia** e com no máximo **120** caracteres | `questions[i].choices[j]: alternativa vazia` |
| V-11 | `questionTime` **> 0** e **múltiplo de 1 s** | `config.questionTime: precisa ser maior que zero (ex.: 30s)` / `use múltiplos de 1s` |
| V-12 | `questionTime` que **não parseia** é **erro**, nunca default silencioso | `config.questionTime: duração inválida: "30" (use 30s, 1m, 45s…)` |
| V-13 | Arquivo que não é um objeto YAML (lista, texto solto) ⇒ erro em `arquivo` | `arquivo: YAML inválido: …` |
| V-14 | `leaderboardTime` parseável como duração, **≥ 0** e **múltiplo de 1 s** (`0s` = manual). Valor que não parseia é erro, nunca default silencioso | `config.leaderboardTime: duração inválida: …` / `precisa ser zero ou positivo` / `use múltiplos de 1s` |

> **Mensagens em pt-BR de propósito:** elas aparecem no painel e na tela de edição, para quem escreve
> o YAML (AGENTS.md regra 13: UI em pt-BR, código em inglês).
> Implementado e coberto em `internal/quiz` (M1) — ver `internal/quiz/quiz.go` e os testes `T-QV-*`.

> Limite superior de alternativas (4? 6?), tamanho máximo de `prompt`, tempo máximo/mínimo aceitável e
> valores default quando `config`/campos faltam: **não decididos** (→ P-28…P-30).

## 5. Lacunas declaradas pelo dono ("falaremos disso depois")

| # | Lacuna | Por que importa |
|---|---|---|
| P-03 | Schema completo/v1 (todas as configurações possíveis) | o próprio dono disse que ainda não sabe |
| P-27 | **Múltiplas respostas corretas** (hoje `correct` é um índice único) | ex.: `correct: [0,2]` ou `correct: [true,false,true]` |
| P-28 | Defaults quando `config` não existe ou um campo falta | "zero config" sugere que tudo deve ter default |
| P-29 | Limite máximo de alternativas por pergunta | UI e layout do celular |
| P-30 | Pontuação por pergunta (`points`)? Existe ou é sempre fixa? | `07-scoring` assume `basePoints` variável |
| P-31 | Tempo **por pergunta** (override do `questionTime` global)? | quizzes mistos (fácil rápido, difícil lento) |
| P-32 | Explicação/comentário por pergunta (mostrar no fim)? | valor pedagógico |
| P-33 | Imagens nas perguntas/alternativas (P-10) | quebra "simples de editar" e afeta o embed |
| P-34 | Campos desconhecidos: **erro** (rigoroso) ou **ignorado** (tolerante)? | decide evolução do formato e compatibilidade |
| P-35 | Versionamento do formato (`version: 1` no topo)? | permite evoluir sem quebrar quizzes antigos |
| P-36 | Nome do quiz na URL: vem do `name:` ou do nome do arquivo? | `17` D-07 usou o arquivo; `name` pode repetir |
| ~~P-37~~ | ~~id persistido ou só memória~~ | **RESOLVIDA (C-12): só memória, novo a cada boot** |
| ~~P-38~~ | ~~id substitui o nome na URL~~ | **RESOLVIDA (C-13): sim — `/q/1234`** |
| ~~P-39~~ | ~~faixa do id~~ | **RESOLVIDA (C-13): 1000–9999** |
| ~~P-40~~ | ~~id aparece na tela~~ | **RESOLVIDA (C-15): sim — o id é exibido na tela como código do quiz, além de estar no link/QR** |
| **P-41** | Se link/QR morre a cada reboot (P-37+P-38), isso é aceitável ou o id deve ser estável? Opções: (a) aceitar como está; (b) gravar `id:` no `.qqq.yaml`; (c) derivar o id de um hash do nome do arquivo | muda se um QR impresso/projetado continua válido depois de reiniciar |
| **P-65** | Nome final do campo `lockOnFirstTap` (alternativas: `singleTap`, `lockAnswer`) | schema público do YAML |
| **P-66** | `showLeaderboard: false` também esconde o **placar final** (que a fala do jogador descreve como "todos os usuários e pontuação")? | semântica da config |

## 6. Regra de compatibilidade (proposta, a confirmar em P-34)

Enquanto P-34 não for decidido, a implementação deve **avisar sem quebrar**: campo desconhecido
⇒ warning na lista de quizzes e na tela de edição, quiz carrega normalmente. Isso preserva a
possibilidade de ambos os caminhos e evita que um quiz antigo vire erro depois de uma evolução do
formato.

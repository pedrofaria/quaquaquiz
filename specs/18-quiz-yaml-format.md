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

### 2.2 `config`

| Campo | Tipo | Exemplo | Semântica |
|---|---|---|---|
| `randomizeQuestions` | bool | `true` | embaralha a ordem das perguntas no início da partida |
| `randomizeChoices` | bool | `true` | embaralha a ordem das alternativas **na visão do jogador** |
| `showLeaderboard` | bool | `true` | exibe placar para os participantes |
| `allowLateJoin` | bool | `false` | permite entrar depois que a partida começou |
| `speedScoring` | bool | `true` | ativa bônus por velocidade na pontuação (ver [`07-scoring`](07-scoring.md)) |
| `questionTime` | duração | `30s` | tempo por pergunta; formato de `time.ParseDuration` do Go (`30s`, `1m`, `45s`) |

### 2.3 `questions[]`

| Campo | Tipo | Exemplo | Semântica |
|---|---|---|---|
| `prompt` | string | `"Qual é a capital da França?"` | enunciado |
| `correct` | int | `0` | **índice 0-based** da alternativa correta dentro de `choices` |
| `choices` | array de **string** | `["Paris", …]` | alternativas, na ordem de exibição (sujeitas a `randomizeChoices`) |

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

## 6. Regra de compatibilidade (proposta, a confirmar em P-34)

Enquanto P-34 não for decidido, a implementação deve **avisar sem quebrar**: campo desconhecido
⇒ warning na lista de quizzes e na tela de edição, quiz carrega normalmente. Isso preserva a
possibilidade de ambos os caminhos e evita que um quiz antigo vire erro depois de uma evolução do
formato.

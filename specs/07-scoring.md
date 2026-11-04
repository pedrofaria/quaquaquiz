# 07 — Pontuação (scoring)

> ⚠️ **Nota do pivot (C-10):** o schema do `.qqq.yaml` **não tem campo de pontos por pergunta**, então
> `basePoints` é constante hoje (valor a definir em **P-30**). A fórmula da §2 continua válida; o que
> muda é de onde vem `basePoints`.

> **Implementação obrigatória:** função pura em `packages/shared/src/scoring/index.ts`.
> **Referência executável (verificada):** [`reference/scoring.reference.ts`](reference/scoring.reference.ts)
> + `node specs/reference/verify.ts` — copie na M0 e cubra com os testes da §4.
> Nenhum outro lugar do código pode recalcular pontos. O servidor chama essa função; a UI só exibe.
> 100% de cobertura de teste nesta função (ver `specs/11` §3).

## 1. Entrada e saída

```ts
export type ScoreInput = {
  /** true se a seleção bate com o gabarito (regra §3) */
  isCorrect: boolean;
  /** pontos-base da pergunta (0–2000) */
  basePoints: number;
  /** tempo desde a abertura da pergunta, medido pelo SERVIDOR */
  elapsedMs: number;
  /** limite da pergunta em ms */
  timeLimitMs: number;
  /** acertos consecutivos ANTES desta pergunta (0 = primeira) */
  currentStreak: number;
  /** settings.speedScoring da sessão congelada */
  speedScoring: boolean;
};

export type ScoreResult = {
  points: number;        // >= 0
  streakAfter: number;   // contador após esta resposta
  speedFactor: number;   // 0.5–1.0 (1.0 quando speedScoring=false ou errada)
  streakBonus: number;   // bônus aplicado
};

export function computeScore(input: ScoreInput): ScoreResult;
```

## 2. Fórmula (normativa)

Seja:

- `B = basePoints`
- `T = timeLimitMs`
- `e = clamp(elapsedMs, 0, T)`
- `ratio = e / T` (0 → respondeu no início; 1 → respondeu no fim)

```
SE !isCorrect:
    points      = 0
    streakAfter = 0
    speedFactor = 1
    streakBonus = 0

SENÃO:
    speedFactor = speedScoring ? (1 - 0.5 * ratio) : 1     // ∈ [0.5, 1]
    baseScore   = round(B * speedFactor)                    // arredondamento half-up
    streakAfter = currentStreak + 1
    streakBonus = min(streakAfter - 1, 3) * 100
    points      = baseScore + streakBonus
```

Regras de borda:

| Caso | Comportamento |
|---|---|
| `T = 0` ou `timeLimitMs <= 0` | `ratio = 1` (pior caso) |
| `elapsedMs < 0` | tratar como `0` |
| `elapsedMs > T` (resposta com grace de 500 ms) | `ratio = 1` → 50% de `B` |
| `B = 0` (pergunta sem pontos) | `points = 0 + streakBonus`? **Não.** Se `B = 0`, `points = 0` e o streak **conta** normalmente (`streakAfter` incrementa). Motivo: enquete não deve inflar placar. |
| `speedScoring = false` | `speedFactor = 1` ⇒ acerto vale sempre `B` (+ streak) |
| `currentStreak` negativo | tratar como `0` |

## 3. Regra de correção (acerto)

| `type` | `isCorrect` ⇔ |
|---|---|
| `single_choice` | `selected.length === 1 && selected[0] === correct[0]` |
| `true_false` | idem (é um `single_choice` de 2 opções) |
| `multi_choice` | conjunto selecionado **é exatamente igual** ao conjunto correto (all-or-nothing — não há crédito parcial no MVP; ADR-0005) |

Implementado em `isAnswerCorrect(choiceIds, correctChoiceIds)` no mesmo módulo, também puro e testado.

## 4. Tabela de referência (casos de teste obrigatórios)

`B = 1000`, `T = 20_000 ms`.

| # | isCorrect | speedScoring | elapsedMs | currentStreak | speedFactor | streakBonus | **points** | streakAfter |
|---|---|---|---|---|---|---|---|---|
| 1 | ✅ | true | 0 | 0 | 1.00 | 0 | **1000** | 1 |
| 2 | ✅ | true | 5_000 | 0 | 0.875 | 0 | **875** | 1 |
| 3 | ✅ | true | 10_000 | 0 | 0.75 | 0 | **750** | 1 |
| 4 | ✅ | true | 15_000 | 0 | 0.625 | 0 | **625** | 1 |
| 5 | ✅ | true | 20_000 | 0 | 0.50 | 0 | **500** | 1 |
| 6 | ✅ | true | 25_000 (com grace) | 0 | 0.50 | 0 | **500** | 1 |
| 7 | ✅ | true | 0 | 1 | 1.00 | 100 | **1100** | 2 |
| 8 | ✅ | true | 0 | 2 | 1.00 | 200 | **1200** | 3 |
| 9 | ✅ | true | 0 | 3 | 1.00 | 300 | **1300** | 4 |
| 10 | ✅ | true | 0 | 7 | 1.00 | 300 (cap) | **1300** | 8 |
| 11 | ❌ | true | 3_000 | 4 | 1.00 | 0 | **0** | 0 |
| 12 | ✅ | false | 19_999 | 0 | 1.00 | 0 | **1000** | 1 |
| 13 | ✅ | true | 10_000 | 0 | 0.75 | 0 | **375** (B=500) | 1 |
| 14 | ✅ | true | 15_000 | 0 | 0.625 | 0 | **1250** (B=2000) | 1 |
| 15 | ✅ | true | 2_498 | 0 | 0.93755 | 0 | **938** (arredondamento) | 1 |

Exemplo do arredondamento half-up: `B=1000, ratio=0.1249` → `speedFactor=0.93755` →
`1000*0.93755 = 937.55` → **938**.

> Implemente `round` explicitamente (`Math.round` no JS já é half-up para positivos — use-o e
> teste com 937.5 → 938).

## 5. Modo assíncrono

No `mode = async`:

- `speedScoring` é **forçado a `false`** no snapshot da sessão (ver `I-S2`), portanto acerto vale
  `basePoints` integral + streak.
- O cronômetro existe por pergunta apenas para registro (`timeLimitSec` ainda limita o tempo de
  resposta); estourar o tempo na assíncrona **fecha a pergunta sem resposta** e a pergunta conta como
  errada (`points = 0`, streak = 0), mas o participante segue para a próxima.
- `elapsedMs` continua sendo gravado para os relatórios.

## 6. Desempate (ranking)

Ordenação determinística do leaderboard e do relatório:

```
ORDER BY score DESC,                 -- pontos totais
         total_elapsed_ms ASC,       -- soma dos elapsedMs das respostas corretas
         joined_at ASC,              -- quem entrou primeiro
         id ASC                      -- determinismo absoluto
```

`total_elapsed_ms` = soma de `elapsedMs` apenas das respostas corretas. Documentado no relatório
como "critério de desempate". Nunca usar o apelido como critério (ordem alfabética é injusta e
`citext` varia).

## 7. Invariantes testáveis

| ID | Invariante | Como testar |
|---|---|---|
| SC-1 | `points === 0` se `!isCorrect` | tabela §4 linhas 11 |
| SC-2 | `points >= 0` sempre | property-based (fast-check, 500 casos) |
| SC-3 | `points <= basePoints + 300` | property-based |
| SC-4 | `speedFactor` monótono decrescente em `elapsedMs` | property-based |
| SC-5 | Determinismo: mesma entrada ⇒ mesma saída | chamada repetida |
| SC-6 | `streakAfter` = `currentStreak + 1` se acertou, `0` se errou | tabela §4 |
| SC-7 | `Σ answers.points_awarded === participants.score` | teste de integração pós-sessão |
| SC-8 | Ordem de chegada de respostas não altera o resultado de cada uma | teste com respostas em ordens aleatórias |

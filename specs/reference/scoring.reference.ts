/**
 * NORMATIVE REFERENCE for scoring (`specs/07-scoring.md`).
 *
 * ⚠️ This file exists to **remove ambiguity**, not to be imported.
 * When M5 starts, port this logic to `internal/session/scoring.go` (Go) and
 * cover it with the §4 table plus the §7 property checks.
 *
 * Run the built-in self-check with:
 *   node specs/reference/verify.ts
 *
 * One-line rule: a correct answer scores `basePoints * speedFactor` (1.0 → 0.5 by elapsed time)
 * plus `100 * min(streak-1, 3)`; a wrong answer scores 0 and resets the streak.
 */

export type QuestionType = 'single_choice' | 'multi_choice' | 'true_false';

export type ScoreInput = {
  isCorrect: boolean;
  basePoints: number;
  elapsedMs: number;
  timeLimitMs: number;
  currentStreak: number;
  speedScoring: boolean;
};

export type ScoreResult = {
  points: number;
  streakAfter: number;
  speedFactor: number;
  streakBonus: number;
};

const clamp = (v: number, lo: number, hi: number): number => Math.min(hi, Math.max(lo, v));

/** Explicit half-up rounding (does not depend on `Math.round` behaviour for negative .5). */
const roundHalfUp = (v: number): number => Math.floor(v + 0.5);

export function computeScore(input: ScoreInput): ScoreResult {
  const { isCorrect, elapsedMs, timeLimitMs, currentStreak, speedScoring } = input;

  const basePoints = clamp(Number.isFinite(input.basePoints) ? input.basePoints : 0, 0, 2000);
  const streakBefore = Math.max(0, Math.trunc(currentStreak || 0));

  if (!isCorrect) {
    return { points: 0, streakAfter: 0, speedFactor: 1, streakBonus: 0 };
  }

  const limit = timeLimitMs > 0 ? timeLimitMs : 0;
  const elapsed = clamp(Number.isFinite(elapsedMs) ? elapsedMs : 0, 0, limit || 0);
  const ratio = limit > 0 ? elapsed / limit : 1; // no limit means worst case
  const speedFactor = speedScoring ? 1 - 0.5 * ratio : 1;

  const streakAfter = streakBefore + 1;
  const streakBonus = Math.min(streakAfter - 1, 3) * 100;

  // A zero-point question (poll) scores 0 but still extends the streak (specs/07 §2).
  const points = basePoints === 0 ? 0 : roundHalfUp(basePoints * speedFactor) + streakBonus;

  return { points, streakAfter, speedFactor, streakBonus };
}

/**
 * Acerto conforme `specs/07` §3:
 * - single_choice / true_false: exatamente 1 selecionada e igual à correta;
 * - multi_choice: conjunto selecionado == conjunto correto (all-or-nothing, ADR-0005).
 */
export function isAnswerCorrect(
  selectedChoiceIds: readonly string[],
  correctChoiceIds: readonly string[],
): boolean {
  const selected = new Set(selectedChoiceIds);
  const correct = new Set(correctChoiceIds);
  if (selected.size === 0 || correct.size === 0) return false;
  if (selected.size !== correct.size) return false;
  for (const id of correct) if (!selected.has(id)) return false;
  return true;
}

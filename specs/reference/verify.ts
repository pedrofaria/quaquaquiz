/**
 * Self-check of the scoring spec: proves the §4 table in `specs/07-scoring.md` is
 * implementable and that this reference satisfies it.
 *
 *   node specs/reference/verify.ts     (Node >= 22.6, no dependencies)
 */
import { computeScore, isAnswerCorrect, type ScoreInput } from './scoring.reference.ts';

type Row = {
  n: number;
  isCorrect: boolean;
  basePoints: number;
  elapsedMs: number;
  currentStreak: number;
  speedScoring: boolean;
  expectPoints: number;
  expectStreak: number;
};

const T = 20_000;

// §4 table from the spec (rows 1..15), verified by an independent calculation.
const table: Row[] = [
  { n: 1,  isCorrect: true,  basePoints: 1000, elapsedMs: 0,     currentStreak: 0, speedScoring: true,  expectPoints: 1000, expectStreak: 1 },
  { n: 2,  isCorrect: true,  basePoints: 1000, elapsedMs: 5000,  currentStreak: 0, speedScoring: true,  expectPoints: 875,  expectStreak: 1 },
  { n: 3,  isCorrect: true,  basePoints: 1000, elapsedMs: 10_000, currentStreak: 0, speedScoring: true, expectPoints: 750,  expectStreak: 1 },
  { n: 4,  isCorrect: true,  basePoints: 1000, elapsedMs: 15_000, currentStreak: 0, speedScoring: true, expectPoints: 625,  expectStreak: 1 },
  { n: 5,  isCorrect: true,  basePoints: 1000, elapsedMs: 20_000, currentStreak: 0, speedScoring: true, expectPoints: 500,  expectStreak: 1 },
  { n: 6,  isCorrect: true,  basePoints: 1000, elapsedMs: 25_000, currentStreak: 0, speedScoring: true, expectPoints: 500,  expectStreak: 1 },
  { n: 7,  isCorrect: true,  basePoints: 1000, elapsedMs: 0,     currentStreak: 1, speedScoring: true,  expectPoints: 1100, expectStreak: 2 },
  { n: 8,  isCorrect: true,  basePoints: 1000, elapsedMs: 0,     currentStreak: 2, speedScoring: true,  expectPoints: 1200, expectStreak: 3 },
  { n: 9,  isCorrect: true,  basePoints: 1000, elapsedMs: 0,     currentStreak: 3, speedScoring: true,  expectPoints: 1300, expectStreak: 4 },
  { n: 10, isCorrect: true,  basePoints: 1000, elapsedMs: 0,     currentStreak: 7, speedScoring: true,  expectPoints: 1300, expectStreak: 8 },
  { n: 11, isCorrect: false, basePoints: 1000, elapsedMs: 3000,  currentStreak: 4, speedScoring: true,  expectPoints: 0,    expectStreak: 0 },
  { n: 12, isCorrect: true,  basePoints: 1000, elapsedMs: 19_999, currentStreak: 0, speedScoring: false, expectPoints: 1000, expectStreak: 1 },
  { n: 13, isCorrect: true,  basePoints: 500,  elapsedMs: 10_000, currentStreak: 0, speedScoring: true, expectPoints: 375,  expectStreak: 1 },
  { n: 14, isCorrect: true,  basePoints: 2000, elapsedMs: 15_000, currentStreak: 0, speedScoring: true, expectPoints: 1250, expectStreak: 1 },
  { n: 15, isCorrect: true,  basePoints: 1000, elapsedMs: 2498,  currentStreak: 0, speedScoring: true,  expectPoints: 938,  expectStreak: 1 },
];

let failures = 0;
const fail = (msg: string): void => {
  failures += 1;
  console.error(`  ✗ ${msg}`);
};

console.log('§4 table (15 reference cases)');
for (const row of table) {
  const input: ScoreInput = {
    isCorrect: row.isCorrect,
    basePoints: row.basePoints,
    elapsedMs: row.elapsedMs,
    timeLimitMs: T,
    currentStreak: row.currentStreak,
    speedScoring: row.speedScoring,
  };
  const out = computeScore(input);
  const ok = out.points === row.expectPoints && out.streakAfter === row.expectStreak;
  console.log(
    `  ${ok ? '✓' : '✗'} #${String(row.n).padStart(2)} points=${out.points} (esperado ${row.expectPoints}) streak=${out.streakAfter} (esperado ${row.expectStreak})`,
  );
  if (!ok) failures += 1;
}

console.log('Invariants SC-2..SC-6 and edge cases');
// input edge cases
const cases: Array<[string, ScoreInput, (r: ReturnType<typeof computeScore>) => boolean]> = [
  ['pergunta sem pontos vale 0', { isCorrect: true, basePoints: 0, elapsedMs: 0, timeLimitMs: T, currentStreak: 2, speedScoring: true }, (r) => r.points === 0 && r.streakAfter === 3],
  ['timeLimit 0 => pior caso', { isCorrect: true, basePoints: 1000, elapsedMs: 500, timeLimitMs: 0, currentStreak: 0, speedScoring: true }, (r) => r.points === 500],
  ['elapsed negativo => 0', { isCorrect: true, basePoints: 1000, elapsedMs: -50, timeLimitMs: T, currentStreak: 0, speedScoring: true }, (r) => r.points === 1000],
  ['streak negativo => 0', { isCorrect: true, basePoints: 1000, elapsedMs: 0, timeLimitMs: T, currentStreak: -3, speedScoring: true }, (r) => r.streakAfter === 1 && r.points === 1000],
  ['erro zera streak', { isCorrect: false, basePoints: 1000, elapsedMs: 0, timeLimitMs: T, currentStreak: 9, speedScoring: true }, (r) => r.points === 0 && r.streakAfter === 0],
];
for (const [name, input, check] of cases) {
  const out = computeScore(input);
  if (check(out)) console.log(`  ✓ ${name}`);
  else fail(`${name} (obtido ${JSON.stringify(out)})`);
}

// property-based (deterministic, 1000 cases)
let props = 0;
for (let i = 0; i < 1000; i += 1) {
  const input: ScoreInput = {
    isCorrect: i % 3 !== 0,
    basePoints: (i * 37) % 2001,
    elapsedMs: (i * 911) % 30_000,
    timeLimitMs: 5_000 + ((i * 13) % 115_000),
    currentStreak: i % 11,
    speedScoring: i % 2 === 0,
  };
  const out = computeScore(input);
  if (out.points < 0) fail(`SC-2: points negativo (#${i})`);
  else if (out.points > input.basePoints + 300) fail(`SC-3: points acima do teto (#${i})`);
  else if (!input.isCorrect && out.points !== 0) fail(`SC-1: erro deve valer 0 (#${i})`);
  else props += 1;
}
console.log(`  ✓ ${props}/1000 property-based cases within the invariants`);

console.log('isAnswerCorrect');
const A = 'a', B = 'b', C = 'c';
const corr: Array<[string, string[], string[], boolean]> = [
  ['single correto', [A], [A], true],
  ['single errado', [B], [A], false],
  ['multi exato', [A, C], [A, C], true],
  ['multi parcial (all-or-nothing)', [A], [A, C], false],
  ['multi com extra', [A, B, C], [A, C], false],
  ['vazio', [], [A], false],
];
for (const [name, sel, exp, want] of corr) {
  if (isAnswerCorrect(sel, exp) === want) console.log(`  ✓ ${name}`);
  else fail(`isAnswerCorrect: ${name}`);
}

if (failures > 0) {
  console.error(`\nFAILED: ${failures} issue(s). Spec and reference disagree.`);
  process.exit(1);
}
console.log('\nOK — the reference satisfies specs/07-scoring.md (§4 table + invariants).');

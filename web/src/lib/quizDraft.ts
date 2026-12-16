// Editable quiz model for the visual editor (specs/17 A1, 13 M3). The form works
// on this draft; the file on disk is still YAML, produced by toYaml. Validation
// here is a convenience for the presenter: the server validates again and its
// errors (specs/18 §4) stay the authority.
import type { QuizDetail } from "./api";

export type DraftConfig = {
  randomizeQuestions: boolean;
  randomizeChoices: boolean;
  showLeaderboard: boolean;
  allowLateJoin: boolean;
  speedScoring: boolean;
  lockOnFirstTap: boolean;
  questionTime: string;
  leaderboardTime: string;
};

export type DraftQuestion = {
  prompt: string;
  correct: number;
  choices: string[];
};

export type QuizDraft = {
  name: string;
  config: DraftConfig;
  questions: DraftQuestion[];
};

export type DraftError = { path: string; message: string };

export const MAX_NAME = 120;
export const MAX_PROMPT = 300;
export const MAX_CHOICE = 120;

export function fromDetail(detail: QuizDetail): QuizDraft {
  return {
    name: detail.name,
    config: {
      randomizeQuestions: detail.config.randomizeQuestions,
      randomizeChoices: detail.config.randomizeChoices,
      showLeaderboard: detail.config.showLeaderboard,
      allowLateJoin: detail.config.allowLateJoin,
      speedScoring: detail.config.speedScoring,
      lockOnFirstTap: detail.config.lockOnFirstTap,
      questionTime: detail.config.questionTime,
      leaderboardTime: detail.config.leaderboardTime ?? "0s",
    },
    questions: detail.questions.map((q) => ({
      prompt: q.prompt,
      correct: q.correct,
      choices: [...q.choices],
    })),
  };
}

// A new quiz starts with the defaults of specs/21 V-06 and one blank question
// (specs/17 P-26 decision: no template).
export function newQuizDraft(): QuizDraft {
  return {
    name: "",
    config: {
      randomizeQuestions: false,
      randomizeChoices: true,
      showLeaderboard: true,
      allowLateJoin: false,
      speedScoring: true,
      lockOnFirstTap: false,
      questionTime: "30s",
      leaderboardTime: "0s",
    },
    questions: [emptyQuestion()],
  };
}

export function emptyQuestion(): DraftQuestion {
  return { prompt: "", correct: 0, choices: ["", ""] };
}

export function addChoice(q: DraftQuestion): DraftQuestion {
  return { ...q, choices: [...q.choices, ""] };
}

// Removing a choice shifts `correct` so it keeps pointing at the same answer;
// if the correct one is removed, the first remaining choice becomes correct.
export function removeChoice(q: DraftQuestion, index: number): DraftQuestion {
  const choices = q.choices.filter((_, i) => i !== index);
  let correct = q.correct;
  if (index === q.correct) correct = 0;
  else if (index < q.correct) correct = q.correct - 1;
  return { ...q, choices, correct };
}

// parseSeconds reads the h/m/s forms the server accepts for questionTime and
// leaderboardTime ("30s", "1m", "1m30s"). Anything else is null.
export function parseSeconds(raw: string): number | null {
  const s = raw.trim();
  const m = /^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$/.exec(s);
  if (!m || s === "") return null;
  const [, h = "0", min = "0", sec = "0"] = m;
  return Number(h) * 3600 + Number(min) * 60 + Number(sec);
}

export function validateDraft(d: QuizDraft): DraftError[] {
  const errs: DraftError[] = [];
  const name = d.name.trim();
  if (name === "") errs.push({ path: "name", message: "obrigatório" });
  else if (name.length > MAX_NAME)
    errs.push({ path: "name", message: `máximo de ${MAX_NAME} caracteres` });

  const qt = parseSeconds(d.config.questionTime);
  if (qt === null)
    errs.push({
      path: "config.questionTime",
      message: "use formato como 30s ou 1m",
    });
  else if (qt <= 0)
    errs.push({
      path: "config.questionTime",
      message: "precisa ser maior que zero",
    });

  const lt = parseSeconds(d.config.leaderboardTime);
  if (lt === null)
    errs.push({
      path: "config.leaderboardTime",
      message: "use formato como 8s (0s = manual)",
    });

  if (d.questions.length === 0)
    errs.push({ path: "questions", message: "precisa de ao menos 1 pergunta" });

  d.questions.forEach((q, i) => {
    const at = `questions[${i}]`;
    if (q.prompt.trim() === "")
      errs.push({ path: `${at}.prompt`, message: "obrigatório" });
    else if (q.prompt.length > MAX_PROMPT)
      errs.push({
        path: `${at}.prompt`,
        message: `máximo de ${MAX_PROMPT} caracteres`,
      });

    if (q.choices.length < 2)
      errs.push({ path: `${at}.choices`, message: "mínimo de 2" });
    q.choices.forEach((c, j) => {
      if (c.trim() === "")
        errs.push({
          path: `${at}.choices[${j}]`,
          message: "alternativa vazia",
        });
      else if (c.length > MAX_CHOICE)
        errs.push({
          path: `${at}.choices[${j}]`,
          message: `máximo de ${MAX_CHOICE} caracteres`,
        });
    });

    if (
      !Number.isInteger(q.correct) ||
      q.correct < 0 ||
      q.correct > q.choices.length - 1
    ) {
      errs.push({
        path: `${at}.correct`,
        message: `fora do intervalo (0..${Math.max(0, q.choices.length - 1)})`,
      });
    }
  });
  return errs;
}

// YAML is written by hand (no YAML library in the bundle). Strings go out
// double-quoted: JSON string syntax is valid YAML, so ':' '#' quotes and
// backslashes in the text cannot break the file.
export function toYaml(d: QuizDraft): string {
  const c = d.config;
  const lines = [
    `name: ${JSON.stringify(d.name)}`,
    "config:",
    `  randomizeQuestions: ${c.randomizeQuestions}`,
    `  randomizeChoices: ${c.randomizeChoices}`,
    `  showLeaderboard: ${c.showLeaderboard}`,
    `  allowLateJoin: ${c.allowLateJoin}`,
    `  speedScoring: ${c.speedScoring}`,
    `  lockOnFirstTap: ${c.lockOnFirstTap}`,
    `  questionTime: ${JSON.stringify(c.questionTime)}`,
    `  leaderboardTime: ${JSON.stringify(c.leaderboardTime)}`,
    "questions:",
  ];
  for (const q of d.questions) {
    lines.push(`  - prompt: ${JSON.stringify(q.prompt)}`);
    lines.push(`    correct: ${q.correct}`);
    lines.push("    choices:");
    for (const choice of q.choices) {
      lines.push(`      - ${JSON.stringify(choice)}`);
    }
  }
  return `${lines.join("\n")}\n`;
}

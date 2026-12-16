import { describe, expect, it } from "vitest";
import {
  addChoice,
  emptyQuestion,
  fromDetail,
  newQuizDraft,
  parseSeconds,
  removeChoice,
  toYaml,
  validateDraft,
  type QuizDraft,
} from "./quizDraft";
import type { QuizDetail } from "./api";

function draft(overrides: Partial<QuizDraft> = {}): QuizDraft {
  return {
    name: "Capitais",
    config: {
      randomizeQuestions: false,
      randomizeChoices: true,
      showLeaderboard: true,
      allowLateJoin: false,
      speedScoring: true,
      lockOnFirstTap: false,
      questionTime: "20s",
      leaderboardTime: "0s",
    },
    questions: [
      { prompt: "Capital da França?", correct: 0, choices: ["Paris", "Lyon"] },
    ],
    ...overrides,
  };
}

describe("parseSeconds", () => {
  it("reads h/m/s durations and rejects the rest", () => {
    expect(parseSeconds("30s")).toBe(30);
    expect(parseSeconds("1m")).toBe(60);
    expect(parseSeconds("1m30s")).toBe(90);
    expect(parseSeconds("0s")).toBe(0);
    expect(parseSeconds("30")).toBeNull();
    expect(parseSeconds("abc")).toBeNull();
    expect(parseSeconds("")).toBeNull();
  });
});

describe("fromDetail", () => {
  it("maps the server payload into the editable draft", () => {
    const detail = {
      id: 1,
      file: "capitais.qqq.yaml",
      name: "Capitais",
      state: "loaded",
      config: {
        randomizeQuestions: true,
        randomizeChoices: false,
        showLeaderboard: true,
        allowLateJoin: false,
        speedScoring: true,
        lockOnFirstTap: false,
        questionTime: "30s",
        leaderboardTime: "8s",
      },
      questions: [{ prompt: "P?", correct: 1, choices: ["a", "b"] }],
    } as QuizDetail;
    const d = fromDetail(detail);
    expect(d.name).toBe("Capitais");
    expect(d.config.leaderboardTime).toBe("8s");
    expect(d.config.randomizeQuestions).toBe(true);
    expect(d.questions).toEqual([
      { prompt: "P?", correct: 1, choices: ["a", "b"] },
    ]);
  });
});

describe("toYaml", () => {
  it("quotes names, prompts and choices so ':' and '#' cannot break the file", () => {
    const yaml = toYaml(
      draft({
        name: "Teste: especial",
        questions: [
          {
            prompt: "Capital: Lisboa #1?",
            correct: 0,
            choices: ["Lisboa: PT", "Porto # 2"],
          },
        ],
      }),
    );
    expect(yaml).toContain('name: "Teste: especial"');
    expect(yaml).toContain('  - prompt: "Capital: Lisboa #1?"');
    expect(yaml).toContain('      - "Lisboa: PT"');
    expect(yaml).toContain('      - "Porto # 2"');
  });

  it("escapes quotes and backslashes", () => {
    const yaml = toYaml(
      draft({
        questions: [
          { prompt: 'Diga "oi" \\ x', correct: 0, choices: ["a", "b"] },
        ],
      }),
    );
    expect(yaml).toContain('- prompt: "Diga \\"oi\\" \\\\ x"');
  });

  it("writes the config in the order the server reads it and quotes durations", () => {
    const yaml = toYaml(draft());
    expect(yaml).toContain('  questionTime: "20s"');
    expect(yaml).toContain('  leaderboardTime: "0s"');
    expect(yaml).toContain("  randomizeChoices: true");
    expect(yaml.startsWith('name: "Capitais"\nconfig:\n')).toBe(true);
  });
});

describe("validateDraft", () => {
  it("accepts a valid draft", () => {
    expect(validateDraft(draft())).toEqual([]);
  });

  it("reports each field with the same path the server uses", () => {
    const paths = (d: QuizDraft) => validateDraft(d).map((e) => e.path);
    expect(paths(draft({ name: "  " }))).toContain("name");
    expect(paths(draft({ questions: [] }))).toContain("questions");
    expect(
      paths(
        draft({
          questions: [{ prompt: " ", correct: 0, choices: ["a", "b"] }],
        }),
      ),
    ).toContain("questions[0].prompt");
    expect(
      paths(
        draft({ questions: [{ prompt: "P", correct: 0, choices: ["a"] }] }),
      ),
    ).toContain("questions[0].choices");
    expect(
      paths(
        draft({
          questions: [{ prompt: "P", correct: 5, choices: ["a", "b"] }],
        }),
      ),
    ).toContain("questions[0].correct");
  });

  it("checks the durations (questionTime > 0, leaderboardTime >= 0)", () => {
    const withConfig = (patch: Partial<QuizDraft["config"]>) =>
      draft({ config: { ...draft().config, ...patch } });
    expect(
      validateDraft(withConfig({ questionTime: "30" })).map((e) => e.path),
    ).toContain("config.questionTime");
    expect(
      validateDraft(withConfig({ questionTime: "0s" })).map((e) => e.path),
    ).toContain("config.questionTime");
    expect(
      validateDraft(withConfig({ leaderboardTime: "8" })).map((e) => e.path),
    ).toContain("config.leaderboardTime");
    expect(validateDraft(withConfig({ leaderboardTime: "0s" }))).toEqual([]);
  });
});

describe("choice helpers", () => {
  it("keeps the correct index pointing at the same answer when a choice is removed", () => {
    const q = { prompt: "P", correct: 2, choices: ["a", "b", "c"] };
    expect(removeChoice(q, 0)).toMatchObject({
      correct: 1,
      choices: ["b", "c"],
    });
    expect(removeChoice(q, 2)).toMatchObject({
      correct: 0,
      choices: ["a", "b"],
    });
  });

  it("adds an empty choice and starts a question with two of them", () => {
    expect(
      addChoice({ prompt: "P", correct: 0, choices: ["a"] }).choices,
    ).toEqual(["a", ""]);
    expect(emptyQuestion().choices.length).toBe(2);
  });
});

describe("newQuizDraft", () => {
  it("starts with the server defaults (specs/21 V-06) and one blank question", () => {
    const d = newQuizDraft();
    expect(d.name).toBe("");
    expect(d.config).toEqual({
      randomizeQuestions: false,
      randomizeChoices: true,
      showLeaderboard: true,
      allowLateJoin: false,
      speedScoring: true,
      lockOnFirstTap: false,
      questionTime: "30s",
      leaderboardTime: "0s",
    });
    expect(d.questions).toEqual([
      { prompt: "", correct: 0, choices: ["", ""] },
    ]);
  });

  it("is not valid until the presenter fills it in", () => {
    const paths = validateDraft(newQuizDraft()).map((e) => e.path);
    expect(paths).toContain("name");
    expect(paths).toContain("questions[0].prompt");
  });
});

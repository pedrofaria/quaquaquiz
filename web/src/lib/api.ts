// Small HTTP client for the panel and the player entry screen. The boot token
// arrives in the URL once and is kept in sessionStorage so internal navigation
// does not carry it around (V-04).

const TOKEN_KEY = "qq.admin.token";

export function readTokenFromUrl(): string | null {
  const params = new URLSearchParams(window.location.search);
  const token = params.get("token");
  if (!token) return null;
  sessionStorage.setItem(TOKEN_KEY, token);
  // Drop the token from the address bar and history.
  params.delete("token");
  const query = params.toString();
  const clean = window.location.pathname + (query ? `?${query}` : "");
  window.history.replaceState({}, "", clean);
  return token;
}

export function adminToken(): string {
  const fromUrl = readTokenFromUrl();
  if (fromUrl) return fromUrl;
  return sessionStorage.getItem(TOKEN_KEY) ?? "";
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly detail?: string;
  readonly errors: { path: string; message: string }[];

  constructor(
    status: number,
    code: string,
    message: string,
    detail?: string,
    errors: { path: string; message: string }[] = [],
  ) {
    super(message);
    this.status = status;
    this.code = code;
    this.detail = detail;
    this.errors = errors;
  }
}

type Problem = {
  title?: string;
  code?: string;
  detail?: string;
  errors?: { path: string; message: string }[];
};

async function request<T>(
  path: string,
  init: RequestInit = {},
  admin = true,
): Promise<T> {
  const headers = new Headers(init.headers);
  if (admin) headers.set("X-QQ-Token", adminToken());
  if (
    init.body &&
    !(init.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(path, {
    ...init,
    headers,
    credentials: "same-origin",
  });
  if (!res.ok) {
    let problem: Problem = {};
    try {
      problem = await res.json();
    } catch {
      // Non JSON error: keep the status text.
    }
    throw new ApiError(
      res.status,
      problem.code ?? "UNKNOWN",
      problem.title ?? res.statusText,
      problem.detail,
      problem.errors ?? [],
    );
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export type QuizState = "loaded" | "enabled" | "running" | "finished";

export type QuizListItem = {
  id: number;
  file: string;
  name: string | null;
  questionCount: number;
  state: QuizState;
  error?: string;
  warnings?: string[];
};

export type QuizConfig = {
  randomizeQuestions: boolean;
  randomizeChoices: boolean;
  showLeaderboard: boolean;
  allowLateJoin: boolean;
  speedScoring: boolean;
  lockOnFirstTap: boolean;
  questionTime: string;
  leaderboardTime: string;
};

export type Question = {
  prompt: string;
  correct: number;
  choices: string[];
};

export type QuizDetail = {
  id: number;
  file: string;
  name: string;
  state: QuizState;
  config: QuizConfig;
  questions: Question[];
  error?: string;
  warnings?: string[];
};

export type ParticipantRow = {
  id: string;
  name: string;
  connected: boolean;
  state: string;
  score: number;
};

export type RankRow = {
  rank: number;
  name: string;
  score: number;
  state: string;
};

export const api = {
  listQuizzes: () => request<{ items: QuizListItem[] }>("/api/admin/quizzes"),

  getQuiz: (id: number) => request<QuizDetail>(`/api/admin/quizzes/${id}`),

  // The quiz file is YAML, so the editor sends the raw text: JSON is a subset of
  // YAML and the server parses both the same way (specs/18).
  saveQuiz: (id: number, yaml: string) =>
    request<QuizDetail>(`/api/admin/quizzes/${id}`, {
      method: "PUT",
      body: yaml,
      headers: { "Content-Type": "text/yaml" },
    }),

  createQuiz: (name: string) =>
    request<QuizDetail>("/api/admin/quizzes", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),

  importQuiz: (file: File) => {
    const body = new FormData();
    body.append("file", file);
    return request<QuizListItem>("/api/admin/import", { method: "POST", body });
  },

  enable: (id: number) =>
    request<{ id: number; state: QuizState }>(
      `/api/admin/quizzes/${id}/enable`,
      {
        method: "POST",
      },
    ),

  disable: (id: number) =>
    request<{ id: number; state: QuizState }>(
      `/api/admin/quizzes/${id}/disable`,
      {
        method: "POST",
      },
    ),

  start: (id: number) =>
    request<{ id: number; state: QuizState }>(
      `/api/admin/quizzes/${id}/start`,
      {
        method: "POST",
      },
    ),

  next: (id: number) =>
    request<{
      id: number;
      state: QuizState;
      resultFile?: string;
      partial?: boolean;
    }>(`/api/admin/quizzes/${id}/next`, {
      method: "POST",
    }),

  stop: (id: number) =>
    request<{
      id: number;
      state: QuizState;
      resultFile: string;
      partial: boolean;
    }>(`/api/admin/quizzes/${id}/stop`, { method: "POST" }),

  participants: (id: number) =>
    request<{ items: ParticipantRow[] }>(
      `/api/admin/quizzes/${id}/participants`,
    ),

  moderate: (id: number, pid: string, action: "kick" | "ban") =>
    request<void>(`/api/admin/quizzes/${id}/participants/${pid}/${action}`, {
      method: "POST",
    }),

  results: (id: number) =>
    request<{ items: RankRow[]; answered: number; participants: number }>(
      `/api/admin/quizzes/${id}/results`,
    ),

  // Public endpoint used by the join screen.
  quizMeta: (id: number) =>
    request<{
      id: number;
      name: string;
      questionCount: number;
      state: QuizState;
    }>(`/api/q/${id}`, {}, false),

  join: (id: number, name: string) =>
    request<{
      participantId: string;
      quizId: number;
      name: string;
      state: QuizState;
    }>(
      `/api/q/${id}/join`,
      { method: "POST", body: JSON.stringify({ name }) },
      false,
    ),
};

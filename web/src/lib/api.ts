// Small HTTP client for the panel. The boot token arrives in the URL once and is
// kept in sessionStorage so internal navigation does not carry it around (V-04).

const TOKEN_KEY = 'qq.admin.token'

export function readTokenFromUrl(): string | null {
  const params = new URLSearchParams(window.location.search)
  const token = params.get('token')
  if (!token) return null
  sessionStorage.setItem(TOKEN_KEY, token)
  // Drop the token from the address bar and history.
  params.delete('token')
  const query = params.toString()
  const clean = window.location.pathname + (query ? `?${query}` : '')
  window.history.replaceState({}, '', clean)
  return token
}

export function adminToken(): string {
  const fromUrl = readTokenFromUrl()
  if (fromUrl) return fromUrl
  return sessionStorage.getItem(TOKEN_KEY) ?? ''
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly detail?: string

  constructor(status: number, code: string, message: string, detail?: string) {
    super(message)
    this.status = status
    this.code = code
    this.detail = detail
  }
}

type Problem = {
  title?: string
  code?: string
  detail?: string
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('X-QQ-Token', adminToken())
  if (init.body && !(init.body instanceof FormData)) {
    headers.set('Content-Type', 'application/json')
  }

  const res = await fetch(path, { ...init, headers })
  if (!res.ok) {
    let problem: Problem = {}
    try {
      problem = await res.json()
    } catch {
      // Non JSON error: keep the status text.
    }
    throw new ApiError(
      res.status,
      problem.code ?? 'UNKNOWN',
      problem.title ?? res.statusText,
      problem.detail,
    )
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

export type QuizState = 'loaded' | 'enabled' | 'running' | 'finished'

export type QuizListItem = {
  id: number
  file: string
  name: string | null
  questionCount: number
  state: QuizState
  error?: string
  warnings?: string[]
}

export const api = {
  listQuizzes: () => request<{ items: QuizListItem[] }>('/api/admin/quizzes'),
}

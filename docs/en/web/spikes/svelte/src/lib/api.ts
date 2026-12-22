// Client HTTP minimal. Session = cookie httpOnly posé par le serveur : aucun jeton côté JS.
const KEY = 'area.apiUrl'
const DEFAULT_URL: string = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

export function getApiUrl(): string {
  try {
    return localStorage.getItem(KEY) ?? DEFAULT_URL
  } catch {
    return DEFAULT_URL
  }
}

export function setApiUrl(url: string): void {
  try {
    localStorage.setItem(KEY, url)
  } catch {
    /* ignoré */
  }
}

export type Component = { name: string; description: string }
export type Service = { name: string; auth: string; actions: Component[]; reactions: Component[] }
export type About = { version: string; services: Service[] }

export class ApiError extends Error {
  constructor(public status: number, public code: string) {
    super(code)
  }
}

async function call<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(new URL(path, getApiUrl()), {
    ...init,
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init.headers ?? {}) },
  })
  const body = res.status === 204 ? null : await res.json().catch(() => null)
  if (!res.ok) throw new ApiError(res.status, body?.error ?? 'unknown')
  return body as T
}

export const login = (username: string, password: string) =>
  call<{ username: string }>('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) })
export const logout = () => call<null>('/auth/logout', { method: 'POST' })
export const fetchAbout = () => call<About>('/about.json')

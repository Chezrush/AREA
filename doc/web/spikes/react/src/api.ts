const KEY = 'apiUrl';
const DEFAULT_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8081';

export function getApiUrl(): string {
  try { return localStorage.getItem(KEY) ?? DEFAULT_URL; } catch { return DEFAULT_URL; }
}
export function setApiUrl(url: string): void {
  try { localStorage.setItem(KEY, url); } catch { /* stockage indisponible */ }
}

export type Component = { name: string; description: string };
export type Service = { name: string; auth: string; actions: Component[]; reactions: Component[] };
export type About = { version: string; services: Service[] };

async function call(path: string, init?: RequestInit): Promise<Response> {
  return fetch(getApiUrl().replace(/\/$/, '') + path, { credentials: 'include', ...init });
}

export async function login(username: string, password: string): Promise<'ok' | 'invalid'> {
  const res = await call('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  });
  if (res.status === 401) return 'invalid';
  if (!res.ok) throw new Error(String(res.status));
  return 'ok';
}
export async function logout(): Promise<void> { await call('/auth/logout', { method: 'POST' }); }
export async function fetchAbout(): Promise<About> {
  const res = await call('/about.json');
  if (!res.ok) throw new Error(String(res.status));
  return res.json() as Promise<About>;
}

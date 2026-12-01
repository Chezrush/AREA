import { ref } from 'vue';

// L'adresse du serveur n'est pas un secret : valeur de build (VITE_API_URL),
// surchargée à l'exécution par localStorage.
const KEY = 'area.apiUrl';
const fallback = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

function read(): string {
  try { return localStorage.getItem(KEY) ?? fallback; } catch { return fallback; }
}

export const apiUrl = ref(read());

export function setApiUrl(url: string): void {
  apiUrl.value = url.replace(/\/+$/, '');
  try { localStorage.setItem(KEY, apiUrl.value); } catch { /* ignoré */ }
}

export interface Component { name: string; description: string }
export interface Service { name: string; auth: string; actions: Component[]; reactions: Component[] }
export interface About { version: string; services: Service[] }

export class HttpError extends Error {
  constructor(public status: number) { super(`HTTP ${status}`); }
}

async function call<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${apiUrl.value}${path}`, {
    ...init,
    credentials: 'include', // cookie de session httpOnly, aucun jeton côté JS
    headers: { 'Content-Type': 'application/json', ...(init.headers ?? {}) },
  });
  if (!res.ok) throw new HttpError(res.status);
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}

export const login = (username: string, password: string) =>
  call<{ username: string }>('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) });
export const logout = () => call<void>('/auth/logout', { method: 'POST' });
export const fetchAbout = () => call<About>('/about.json');

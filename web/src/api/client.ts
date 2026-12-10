// Same origin as the web client: Traefik routes /api to the gateway (ADR 0011), so no CORS.
const DEFAULT_API_URL = '/api';

export const API_URL = (import.meta.env.VITE_API_URL || DEFAULT_API_URL).replace(/\/+$/, '');

// A response outside 2xx. `body` holds the server's error payload, for the caller to show.
export class ApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, body: unknown) {
    super(`API request failed with status ${String(status)}`);
    this.name = 'ApiError';
    this.status = status;
    this.body = body;
  }
}

// application/json, and JSON-based types such as application/problem+json (RFC 9457 errors).
function isJson(contentType: string): boolean {
  const mediaType = contentType.split(';')[0]?.trim().toLowerCase() ?? '';
  return mediaType === 'application/json' || mediaType.endsWith('+json');
}

async function readBody(response: Response): Promise<unknown> {
  if (response.status === 204) return undefined;
  return isJson(response.headers.get('Content-Type') ?? '') ? response.json() : response.text();
}

// Calls the AREA server. The session lives in an httpOnly cookie set by the server:
// the browser sends it thanks to `credentials: 'include'`, and this code never sees a token.
// The result type is not checked at runtime; it will come from the OpenAPI description (T018).
export async function apiFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set('Accept', 'application/json');
  if (typeof init.body === 'string' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const response = await fetch(`${API_URL}${path}`, { ...init, headers, credentials: 'include' });
  const body = await readBody(response);
  if (!response.ok) throw new ApiError(response.status, body);
  return body as T;
}

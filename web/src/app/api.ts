import { createApiClient } from '@area/api-client';

/**
 * Client of the AREA API. The API is served on the same origin under `/api` (Traefik in production,
 * the Vite proxy in development), and the session is an `HttpOnly` cookie the browser sends itself.
 */
export const api = createApiClient({ baseUrl: new URL('/api', window.location.origin).href });

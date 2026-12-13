import createClient, { type Client, type Middleware } from 'openapi-fetch';

import type { components, paths } from './schema.gen';

export type { components, operations, paths } from './schema.gen';

/** A schema of the API contract by name, for example `Schema<'Workflow'>`. */
export type Schema<Name extends keyof components['schemas']> = components['schemas'][Name];

/** Typed client of the AREA HTTP API: paths, parameters, bodies and responses come from the contract. */
export type ApiClient = Client<paths>;

/** Options of {@link createApiClient}. */
export interface ApiClientOptions {
  /** Base URL of the API, `/api` included, for example `http://10.0.2.2:8080/api`. */
  baseUrl: string;
  /**
   * Returns the bearer session token, or `null` when signed out. The mobile client sets it; the web
   * client leaves it out, since its session is an `HttpOnly` cookie the browser sends by itself.
   */
  getToken?: () => string | null | Promise<string | null>;
  /** Replaces the global `fetch`, for tests. */
  fetch?: typeof globalThis.fetch;
}

/** Creates a client of the AREA HTTP API for the given server. */
export function createApiClient({ baseUrl, getToken, fetch }: ApiClientOptions): ApiClient {
  const client = createClient<paths>(fetch ? { baseUrl, fetch } : { baseUrl });
  if (getToken) {
    client.use(bearerSession(getToken));
  }
  return client;
}

/** Adds `Authorization: Bearer <token>` to every request while a token exists. */
function bearerSession(getToken: NonNullable<ApiClientOptions['getToken']>): Middleware {
  return {
    async onRequest({ request }) {
      // Read on each request, so a login or a logout applies without creating a new client.
      const token = await getToken();
      if (token) {
        request.headers.set('Authorization', `Bearer ${token}`);
      }
      return request;
    },
  };
}

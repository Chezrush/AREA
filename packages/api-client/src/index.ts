import createClient, { type Client } from 'openapi-fetch';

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
  /** Replaces the global `fetch`, for tests. */
  fetch?: typeof globalThis.fetch;
}

/** Creates a client of the AREA HTTP API for the given server. */
export function createApiClient({ baseUrl, fetch }: ApiClientOptions): ApiClient {
  return createClient<paths>(fetch ? { baseUrl, fetch } : { baseUrl });
}

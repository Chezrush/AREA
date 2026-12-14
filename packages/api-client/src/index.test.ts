import { describe, expect, it, vi } from 'vitest';

import { createApiClient, type Schema } from './index';

const baseUrl = 'http://area.test/api';

/** A fetch double that answers every request with `body` and records the requests. */
function fakeFetch(status: number, body: unknown, contentType = 'application/json') {
  return vi.fn(
    async (_input: RequestInfo | URL, _init?: RequestInit) =>
      new Response(JSON.stringify(body), { status, headers: { 'Content-Type': contentType } }),
  );
}

describe('createApiClient', () => {
  it('calls the path of the contract under the base URL and returns typed data', async () => {
    const health: Schema<'HealthReport'> = { status: 'ok', checks: {} };
    const fetch = fakeFetch(200, health);
    const api = createApiClient({ baseUrl, fetch });

    const { data, error } = await api.GET('/health');

    expect(error).toBeUndefined();
    expect(data).toEqual(health);
    // openapi-fetch hands fetch a ready Request.
    const request = fetch.mock.calls[0]?.[0];
    expect(request).toBeInstanceOf(Request);
    expect((request as Request).method).toBe('GET');
    expect((request as Request).url).toBe(`${baseUrl}/health`);
  });

  it('returns a documented non-2xx body as the error', async () => {
    const failing: Schema<'HealthReport'> = {
      status: 'fail',
      checks: { identity: { status: 'fail', latencyMs: 2000, error: 'DeadlineExceeded' } },
    };
    const api = createApiClient({ baseUrl, fetch: fakeFetch(503, failing) });

    const { data, error } = await api.GET('/health');

    expect(data).toBeUndefined();
    expect(error).toEqual(failing);
  });

  it('exposes the problem details of an API error, with its stable code', async () => {
    const problem: Schema<'Problem'> = {
      type: 'about:blank',
      title: 'Unauthorized',
      status: 401,
      code: 'auth.unauthenticated',
    };
    const api = createApiClient({
      baseUrl,
      fetch: fakeFetch(401, problem, 'application/problem+json'),
    });

    const { error, response } = await api.GET('/v1/auth/me');

    expect(response.status).toBe(401);
    expect(error).toEqual(problem);
  });
});

describe('bearer session', () => {
  /** The Authorization header of the n-th request the fetch double received. */
  function sentAuthorization(fetch: ReturnType<typeof fakeFetch>, call = 0) {
    const request = fetch.mock.calls[call]?.[0];
    if (!(request instanceof Request)) {
      throw new Error(`no request number ${call}`);
    }
    return request.headers.get('Authorization');
  }

  it('sends the token of getToken as a bearer token', async () => {
    const fetch = fakeFetch(200, {});
    const api = createApiClient({ baseUrl, fetch, getToken: () => 'secret-token' });

    await api.GET('/v1/auth/me');

    expect(sentAuthorization(fetch)).toBe('Bearer secret-token');
  });

  it('waits for an asynchronous getToken, as secure storage is', async () => {
    const fetch = fakeFetch(200, {});
    const api = createApiClient({ baseUrl, fetch, getToken: async () => 'stored-token' });

    await api.GET('/v1/auth/me');

    expect(sentAuthorization(fetch)).toBe('Bearer stored-token');
  });

  it('sends no Authorization header while signed out', async () => {
    const fetch = fakeFetch(200, {});
    const api = createApiClient({ baseUrl, fetch, getToken: () => null });

    await api.GET('/v1/auth/me');

    expect(sentAuthorization(fetch)).toBeNull();
  });

  it('sends no Authorization header without getToken, as on the web', async () => {
    const fetch = fakeFetch(200, {});
    const api = createApiClient({ baseUrl, fetch });

    await api.GET('/v1/auth/me');

    expect(sentAuthorization(fetch)).toBeNull();
  });

  it('reads the token again on each request, so a login applies at once', async () => {
    const fetch = fakeFetch(200, {});
    let token: string | null = null;
    const api = createApiClient({ baseUrl, fetch, getToken: () => token });

    await api.GET('/v1/auth/me');
    token = 'new-token';
    await api.GET('/v1/auth/me');

    expect(sentAuthorization(fetch, 1)).toBe('Bearer new-token');
    expect(sentAuthorization(fetch)).toBeNull();
  });
});

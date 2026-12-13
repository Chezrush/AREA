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

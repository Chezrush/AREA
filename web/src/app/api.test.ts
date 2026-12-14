import { afterEach, describe, expect, it, vi } from 'vitest';

describe('api', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.resetModules();
  });

  it('calls the API on the same origin, under /api, without an Authorization header', async () => {
    const fetch = vi.fn(async (_input: RequestInfo | URL) =>
      Response.json({ status: 'ok', checks: {} }),
    );
    // openapi-fetch keeps the fetch it finds when the client is created: stub it before the import.
    vi.stubGlobal('fetch', fetch);
    const { api } = await import('./api');

    const { data } = await api.GET('/health');

    expect(data).toEqual({ status: 'ok', checks: {} });
    const request = fetch.mock.calls[0]?.[0];
    if (!(request instanceof Request)) {
      throw new Error('no request sent');
    }
    expect(request.url).toBe(`${window.location.origin}/api/health`);
    expect(request.headers.get('Authorization')).toBeNull();
  });
});

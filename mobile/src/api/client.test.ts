import { afterEach, describe, expect, it, jest } from '@jest/globals';

import { createAreaApi } from './client';

/** Replaces the global fetch and returns the request it received. */
function stubFetch() {
  const fetch = jest.fn(async (_input: RequestInfo | URL) =>
    Response.json({ status: 'ok', checks: {} }),
  );
  globalThis.fetch = fetch as typeof globalThis.fetch;
  return () => {
    const request = fetch.mock.calls[0]?.[0];
    if (!(request instanceof Request)) {
      throw new Error('no request sent');
    }
    return request;
  };
}

const realFetch = globalThis.fetch;

describe('createAreaApi', () => {
  afterEach(() => {
    globalThis.fetch = realFetch;
  });

  it('calls the API under /api of the configured server', async () => {
    const sent = stubFetch();

    await createAreaApi('http://10.0.2.2:8080').GET('/health');

    expect(sent().url).toBe('http://10.0.2.2:8080/api/health');
  });

  it('ignores trailing slashes typed after the address', async () => {
    const sent = stubFetch();

    await createAreaApi('http://10.0.2.2:8080//').GET('/health');

    expect(sent().url).toBe('http://10.0.2.2:8080/api/health');
  });

  it('sends the session token as a bearer token', async () => {
    const sent = stubFetch();

    await createAreaApi('http://10.0.2.2:8080', async () => 'stored-token').GET('/v1/auth/me');

    expect(sent().headers.get('Authorization')).toBe('Bearer stored-token');
  });
});

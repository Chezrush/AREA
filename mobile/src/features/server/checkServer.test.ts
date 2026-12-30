import { afterEach, describe, expect, it, jest } from '@jest/globals';

import { checkServer, normalizeAddress } from './checkServer';

type Reply = Response | Error | 'hang';

const health = { status: 'ok', checks: {} };
const services = [{ id: 'github', name: { en: 'GitHub', fr: 'GitHub' } }];
const about = { schema_version: 1, catalog_version: 'abc', services };
const realFetch = globalThis.fetch;

/** Answers each path with its reply; 'hang' never answers until the request is aborted. */
function serve(replies: Record<string, Reply>) {
  const fetch = jest.fn(async (input: RequestInfo | URL) => {
    if (!(input instanceof Request)) {
      throw new Error('expected a Request');
    }
    const reply = replies[new URL(input.url).pathname];
    if (reply === 'hang') {
      return new Promise<Response>((_resolve, reject) => {
        input.signal.addEventListener('abort', () =>
          reject(new DOMException('aborted', 'AbortError')),
        );
      });
    }
    if (reply instanceof Error) {
      throw reply;
    }
    return reply ?? new Response('not found', { status: 404 });
  });
  globalThis.fetch = fetch as typeof globalThis.fetch;
  return fetch;
}

afterEach(() => {
  globalThis.fetch = realFetch;
});

describe('normalizeAddress', () => {
  it.each([
    ['http://10.0.2.2:8080', 'http://10.0.2.2:8080'],
    ['  10.0.2.2:8080  ', 'http://10.0.2.2:8080'],
    ['HTTPS://area.example.com/', 'https://area.example.com'],
    ['http://area.example.com/area//', 'http://area.example.com/area'],
  ])('turns %j into %j', (input, expected) => {
    expect(normalizeAddress(input)).toBe(expected);
  });

  it.each(['', '   ', 'ftp://area.example.com', 'http://', 'http://bad host', 'http://a.b?x=1'])(
    'refuses %j',
    (input) => {
      expect(normalizeAddress(input)).toBeNull();
    },
  );
});

describe('checkServer', () => {
  it('accepts a healthy AREA server and returns the address to save', async () => {
    const fetch = serve({
      '/api/health': Response.json(health),
      '/api/about.json': Response.json(about),
    });

    await expect(checkServer(' 10.0.2.2:8080/ ')).resolves.toEqual({
      ok: true,
      address: 'http://10.0.2.2:8080',
      degraded: false,
      services,
    });
    expect(fetch).toHaveBeenCalledTimes(2);
  });

  it('accepts a server whose internal services are partly down, flagged as degraded', async () => {
    serve({
      '/api/health': Response.json({ status: 'fail', checks: {} }, { status: 503 }),
      '/api/about.json': Response.json(about),
    });

    await expect(checkServer('http://10.0.2.2:8080')).resolves.toMatchObject({
      ok: true,
      degraded: true,
      services,
    });
  });

  it('refuses an invalid address without any request', async () => {
    const fetch = serve({});

    await expect(checkServer('ftp://nope')).resolves.toEqual({
      ok: false,
      reason: 'invalid_address',
    });
    expect(fetch).not.toHaveBeenCalled();
  });

  it('reports an unreachable server', async () => {
    serve({ '/api/health': new TypeError('Network request failed') });

    await expect(checkServer('http://10.0.2.2:8080')).resolves.toEqual({
      ok: false,
      reason: 'unreachable',
    });
  });

  it('gives up after the timeout', async () => {
    serve({ '/api/health': 'hang' });

    await expect(checkServer('http://10.0.2.2:8080', 20)).resolves.toEqual({
      ok: false,
      reason: 'timeout',
    });
  });

  it('refuses a web server that is not AREA (HTML page)', async () => {
    serve({ '/api/health': new Response('<html></html>', { status: 200 }) });

    await expect(checkServer('http://example.com')).resolves.toEqual({
      ok: false,
      reason: 'not_area',
    });
  });

  it('refuses a server without the AREA endpoints (404)', async () => {
    serve({});

    await expect(checkServer('http://example.com')).resolves.toEqual({
      ok: false,
      reason: 'not_area',
    });
  });

  it('refuses a catalogue in a schema version the app does not know', async () => {
    serve({
      '/api/health': Response.json(health),
      '/api/about.json': Response.json({ ...about, schema_version: 2 }),
    });

    await expect(checkServer('http://10.0.2.2:8080')).resolves.toEqual({
      ok: false,
      reason: 'incompatible',
    });
  });
});

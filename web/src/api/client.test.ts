import { afterEach, describe, expect, it, vi } from 'vitest';
import { API_URL, ApiError, apiFetch } from './client';

function stubFetch(response: Response) {
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(response);
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

function lastRequest(fetchMock: ReturnType<typeof stubFetch>) {
  const call = fetchMock.mock.calls.at(-1);
  if (!call) throw new Error('fetch was not called');
  const [url, init] = call;
  return { url, init: init ?? {}, headers: new Headers(init?.headers) };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('apiFetch', () => {
  it('calls the server URL and always sends cookies', async () => {
    const fetchMock = stubFetch(Response.json({ ok: true }));

    await apiFetch('/about.json', { credentials: 'omit' });

    const { url, init } = lastRequest(fetchMock);
    expect(url).toBe(`${API_URL}/about.json`);
    expect(init.credentials).toBe('include');
  });

  it('returns the parsed JSON body', async () => {
    stubFetch(Response.json({ version: '1' }));

    await expect(apiFetch<{ version: string }>('/about.json')).resolves.toEqual({ version: '1' });
  });

  it('sends a string body as JSON', async () => {
    const fetchMock = stubFetch(new Response(null, { status: 204 }));

    await apiFetch('/auth/login', { method: 'POST', body: JSON.stringify({ a: 1 }) });

    expect(lastRequest(fetchMock).headers.get('Content-Type')).toBe('application/json');
  });

  it('returns undefined on 204 No Content', async () => {
    stubFetch(new Response(null, { status: 204 }));

    await expect(apiFetch('/auth/logout', { method: 'POST' })).resolves.toBeUndefined();
  });

  it('throws an ApiError with the status and the error body', async () => {
    stubFetch(Response.json({ error: 'invalid_credentials' }, { status: 401 }));

    const error: unknown = await apiFetch('/auth/login').catch((e: unknown) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 401, body: { error: 'invalid_credentials' } });
  });

  it('parses the server error format application/problem+json', async () => {
    const problem = { type: 'about:blank', title: 'Service Unavailable', status: 503 };
    stubFetch(
      new Response(JSON.stringify(problem), {
        status: 503,
        headers: { 'Content-Type': 'application/problem+json; charset=utf-8' },
      }),
    );

    const error: unknown = await apiFetch('/health').catch((e: unknown) => e);

    expect(error).toMatchObject({ status: 503, body: problem });
  });

  it('keeps a non-JSON error body as text', async () => {
    stubFetch(
      new Response('Bad Gateway', { status: 502, headers: { 'Content-Type': 'text/plain' } }),
    );

    const error: unknown = await apiFetch('/health').catch((e: unknown) => e);

    expect(error).toMatchObject({ status: 502, body: 'Bad Gateway' });
  });
});

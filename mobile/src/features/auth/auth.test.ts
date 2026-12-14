import { afterEach, describe, expect, it, jest } from '@jest/globals';

import { createAreaApi } from '@/api/client';

import { credentialsErrors, login, register } from './auth';

const realFetch = globalThis.fetch;
const credentials = { email: 'ada@example.com', password: 'correct horse battery' };

/** Answers every request with one response and returns the requests it received. */
function answer(response: Response | Error) {
  const fetch = jest.fn(async (_input: RequestInfo | URL) => {
    if (response instanceof Error) {
      throw response;
    }
    return response;
  });
  globalThis.fetch = fetch as typeof globalThis.fetch;
  return fetch;
}

function problem(status: number, code: string, errors?: { field: string; code: string }[]) {
  return Response.json(
    { type: 'about:blank', title: 'Error', status, code, ...(errors ? { errors } : {}) },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );
}

const api = () => createAreaApi('http://10.0.2.2:8080');

afterEach(() => {
  globalThis.fetch = realFetch;
});

describe('login', () => {
  it('asks for a bearer session and returns its token', async () => {
    const fetch = answer(
      Response.json({ user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' }),
    );

    await expect(login(api(), credentials)).resolves.toEqual({ ok: true, token: 'session-token' });
    const request = fetch.mock.calls[0]?.[0];
    if (!(request instanceof Request)) throw new Error('no request');
    expect(request.url).toBe('http://10.0.2.2:8080/api/v1/auth/login');
    await expect(request.json()).resolves.toEqual({ ...credentials, session: 'bearer' });
  });

  it('reports wrong credentials on the whole form', async () => {
    answer(problem(401, 'auth.invalid_credentials'));

    await expect(login(api(), credentials)).resolves.toEqual({
      ok: false,
      errors: { form: 'auth.invalid_credentials' },
    });
  });

  it('reports an unreachable server', async () => {
    answer(new TypeError('Network request failed'));

    await expect(login(api(), credentials)).resolves.toEqual({
      ok: false,
      errors: { form: 'server.unavailable' },
    });
  });
});

describe('register', () => {
  it('creates the account', async () => {
    answer(Response.json({}, { status: 201 }));

    await expect(register(api(), credentials)).resolves.toEqual({ ok: true });
  });

  it('puts field errors on their field', async () => {
    answer(
      problem(422, 'request.validation_failed', [
        { field: '/password', code: 'validation.too_short' },
      ]),
    );

    await expect(register(api(), credentials)).resolves.toEqual({
      ok: false,
      errors: { password: 'validation.too_short' },
    });
  });
});

describe('credentialsErrors', () => {
  it('keeps the first code of each field and sends unknown fields to the form', () => {
    expect(
      credentialsErrors({
        type: 'about:blank',
        title: 'Error',
        status: 422,
        code: 'request.validation_failed',
        errors: [
          { field: '/email', code: 'validation.format', message: '' },
          { field: '/email', code: 'auth.email_taken', message: '' },
          { field: '/other', code: 'validation.invalid', message: '' },
        ],
      }),
    ).toEqual({ email: 'validation.format', form: 'request.validation_failed' });
  });

  it('uses a generic error without a problem body', () => {
    expect(credentialsErrors(undefined)).toEqual({ form: 'unknown.default' });
  });
});

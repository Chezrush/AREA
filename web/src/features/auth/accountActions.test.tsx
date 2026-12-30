import { useQuery } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ApiError } from '@/app/ApiError';
import { Providers } from '@/app/Providers';
import { i18n } from '@/i18n/i18n';
import { answerAuth, noContent, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import {
  credentialsErrors,
  useConfirmEmail,
  useLogin,
  useLogout,
  useRegister,
} from './accountActions';
import { useSession } from './useSession';

const credentials = { email: 'ada@example.com', password: 'a long password' };

function render<Result>(hook: () => Result) {
  return renderHook(hook, { wrapper: Providers }).result;
}

describe('useLogin', () => {
  it('asks for a cookie session and shows the user at once', async () => {
    const requests = answerAuth({
      me: problem(401, 'auth.unauthenticated'),
      login: () => Response.json({ user: ada, expiresAt: '2027-01-13T10:00:00Z' }),
    });
    const hooks = render(() => ({ session: useSession(), login: useLogin() }));
    await waitFor(() => expect(hooks.current.session.data).toBeNull());

    await act(() => hooks.current.login.mutateAsync(credentials));

    await waitFor(() => expect(hooks.current.session.data).toEqual(ada));
    expect(await requests.at(-1)?.json()).toEqual({ ...credentials, session: 'cookie' });
  });

  it('gives the code of a refusal and leaves the visitor logged out', async () => {
    answerAuth({
      me: problem(401, 'auth.unauthenticated'),
      login: problem(401, 'auth.invalid_credentials'),
    });
    const hooks = render(() => ({ session: useSession(), login: useLogin() }));

    await act(() =>
      expect(hooks.current.login.mutateAsync(credentials)).rejects.toMatchObject({
        code: 'auth.invalid_credentials',
      }),
    );

    await waitFor(() => expect(hooks.current.session.data).toBeNull());
  });
});

describe('useRegister', () => {
  it('asks for the email in the language of the interface', async () => {
    await i18n.changeLanguage('fr');
    const requests = answerAuth({ register: () => Response.json(ada, { status: 201 }) });
    const register = render(() => useRegister());

    await act(() => register.current.mutateAsync(credentials));

    expect(requests[0]?.headers.get('Accept-Language')).toBe('fr');
    expect(await requests[0]?.json()).toEqual(credentials);
  });
});

describe('useConfirmEmail', () => {
  it('sends the token and the password', async () => {
    const requests = answerAuth({ confirm: noContent });
    const confirm = render(() => useConfirmEmail());

    const body = { token: 'a-token', password: credentials.password };

    await act(() => confirm.current.mutateAsync(body));

    expect(await requests[0]?.json()).toEqual(body);
  });
});

describe('useLogout', () => {
  it.each([
    ['the session is open', noContent],
    ['the session has already ended', problem(401, 'auth.unauthenticated')],
  ])('forgets the user and their data when %s', async (_case, logout) => {
    answerAuth({ me: () => Response.json(ada), logout });
    let loads = 0;
    const hooks = renderHook(
      ({ showsData }) => ({
        session: useSession(),
        logout: useLogout(),
        data: useQuery({ queryKey: ['private'], queryFn: () => ++loads, enabled: showsData }),
      }),
      { wrapper: Providers, initialProps: { showsData: true } },
    );
    await waitFor(() => expect(hooks.result.current.data.data).toBe(1));
    await waitFor(() => expect(hooks.result.current.session.data).toEqual(ada));
    hooks.rerender({ showsData: false });

    await act(() => hooks.result.current.logout.mutateAsync());

    await waitFor(() => expect(hooks.result.current.session.data).toBeNull());
    expect(hooks.result.current.data.data).toBeUndefined();
  });

  it('keeps the user logged in when the server cannot answer', async () => {
    answerAuth({ me: () => Response.json(ada), logout: () => new Response('', { status: 502 }) });
    const hooks = render(() => ({ session: useSession(), logout: useLogout() }));
    await waitFor(() => expect(hooks.current.session.data).toEqual(ada));

    await act(() =>
      expect(hooks.current.logout.mutateAsync()).rejects.toMatchObject({
        code: 'server.unavailable',
      }),
    );

    expect(hooks.current.session.data).toEqual(ada);
  });
});

describe('credentialsErrors', () => {
  it('puts each code on its field', () => {
    const error = new ApiError('request.validation_failed', [
      { field: '/email', code: 'auth.email_taken', message: '' },
      { field: '/password', code: 'validation.too_short', message: '' },
    ]);

    expect(credentialsErrors(error)).toEqual({
      email: 'auth.email_taken',
      password: 'validation.too_short',
    });
  });

  it('gives the other errors to the whole form', () => {
    expect(credentialsErrors(new ApiError('auth.rate_limited'))).toEqual({
      form: 'auth.rate_limited',
    });
    expect(credentialsErrors(new Error('bug'))).toEqual({ form: 'unknown.default' });
  });
});

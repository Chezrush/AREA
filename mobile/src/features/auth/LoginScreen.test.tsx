import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { BackHandler } from 'react-native';

import { createAreaApi } from '@/api/client';
import { i18n } from '@/i18n';

import { LoginScreen } from './LoginScreen';
import { useSession } from './SessionProvider';

const mockRouter = { push: jest.fn() };
jest.mock('expo-router', () => ({
  useFocusEffect: () => {},
  useRouter: () => mockRouter,
}));
jest.mock('./SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'http://10.0.2.2:8080', ready: true, setAddress: jest.fn() }),
}));

const signIn = jest.fn(async (_token: string) => {});
const realFetch = globalThis.fetch;

/** Call after stubbing fetch: openapi-fetch keeps the fetch it finds when the client is created. */
function withSession(endedBecause: string | null = null) {
  jest.mocked(useSession).mockReturnValue({
    signedIn: false,
    ready: true,
    api: createAreaApi('http://10.0.2.2:8080'),
    endedBecause,
    signIn,
    signOut: async () => {},
  });
}

async function fillAndSubmit(email: string, password: string) {
  await fireEvent.changeText(screen.getByLabelText('Email'), email);
  await fireEvent.changeText(screen.getByLabelText('Password'), password);
  await fireEvent.press(screen.getByRole('button', { name: 'Log in' }));
}

describe('LoginScreen', () => {
  beforeEach(async () => {
    globalThis.fetch = realFetch;
    signIn.mockClear();
    await i18n.changeLanguage('en');
  });

  it('opens the session with the token of the server', async () => {
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json({ user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' }),
    ) as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);

    await fillAndSubmit('ada@example.com', 'correct horse battery');

    await waitFor(() => expect(signIn).toHaveBeenCalledWith('session-token'));
  });

  it('asks for both fields before calling the server', async () => {
    const fetch = jest.fn(async (_input: RequestInfo | URL) => Response.json({}));
    globalThis.fetch = fetch as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);

    await fireEvent.press(screen.getByRole('button', { name: 'Log in' }));

    expect(await screen.findAllByText(/Fill in this field\./)).toHaveLength(2);
    expect(fetch).not.toHaveBeenCalled();
  });

  it('shows wrong credentials as an alert, in French too', async () => {
    await i18n.changeLanguage('fr');
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json(
        {
          type: 'about:blank',
          title: 'Unauthorized',
          status: 401,
          code: 'auth.invalid_credentials',
        },
        { status: 401, headers: { 'Content-Type': 'application/problem+json' } },
      ),
    ) as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);

    await fireEvent.changeText(screen.getByLabelText('E-mail'), 'ada@example.com');
    await fireEvent.changeText(screen.getByLabelText('Mot de passe'), 'wrong password');
    await fireEvent.press(screen.getByRole('button', { name: 'Se connecter' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/incorrect/);
    expect(signIn).not.toHaveBeenCalled();
  });

  it('explains that a session ended on its own', async () => {
    withSession('auth.unauthenticated');
    await render(<LoginScreen />);

    expect(screen.getByRole('alert')).toHaveTextContent(/Your session has ended\. Log in again\./);
  });

  it('tells a staff account without an authenticator application that it cannot sign in', async () => {
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json(
        {
          challenge: 'c',
          methods: [],
          expiresAt: '2027-01-01T00:05:00Z',
          enrolmentRequired: true,
        },
        { status: 202 },
      ),
    ) as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);

    await fillAndSubmit('ada@example.com', 'correct horse battery');

    expect(await screen.findByText(/no authenticator application yet/)).toBeOnTheScreen();
    expect(screen.getByLabelText('Password')).toBeOnTheScreen();
    expect(signIn).not.toHaveBeenCalled();
  });

  it.each([
    [200, { user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' }],
    [401, { code: 'auth.invalid_second_step' }],
    [401, { code: 'auth.challenge_expired' }],
  ])('asks for the second step, answered %i %j', async (status, body) => {
    globalThis.fetch = jest.fn(async (input: RequestInfo | URL) =>
      (input as Request).url.endsWith('/second-step')
        ? Response.json(body, { status })
        : Response.json(
            { challenge: 'c', methods: ['totp'], expiresAt: '2027-01-01T00:05:00Z' },
            { status: 202 },
          ),
    ) as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);
    await fillAndSubmit('ada@example.com', 'correct horse battery');
    expect(signIn).not.toHaveBeenCalled();

    await fireEvent.changeText(await screen.findByLabelText('Code of your application'), '123456');
    await fireEvent.press(screen.getByRole('button', { name: 'Verify' }));

    if (status === 200) {
      await waitFor(() => expect(signIn).toHaveBeenCalledWith('session-token'));
    } else if ('code' in body && body.code === 'auth.challenge_expired') {
      expect(await screen.findByText(/Enter your password again/)).toBeOnTheScreen();
      expect(screen.getByLabelText('Password')).toBeOnTheScreen();
    } else {
      expect(await screen.findByText(/already used/)).toBeOnTheScreen();
    }
  });

  const challenged = () =>
    jest.fn(async (input: RequestInfo | URL) =>
      (input as Request).url.endsWith('/second-step')
        ? Response.json({ user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' })
        : Response.json(
            { challenge: 'c', methods: ['totp'], expiresAt: '2027-01-01T00:05:00Z' },
            { status: 202 },
          ),
    ) as typeof globalThis.fetch;

  it('shows an error when the session cannot be saved', async () => {
    globalThis.fetch = challenged();
    signIn.mockRejectedValueOnce(new Error('no secure storage'));
    withSession();
    await render(<LoginScreen />);
    await fillAndSubmit('ada@example.com', 'correct horse battery');

    await fireEvent.changeText(await screen.findByLabelText('Code of your application'), '123456');
    await fireEvent.press(screen.getByRole('button', { name: 'Verify' }));

    expect(await screen.findByText(/Something went wrong/)).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Verify' })).toBeEnabled();
  });

  it('returns to the password with the Android back button', async () => {
    const listen = jest.spyOn(BackHandler, 'addEventListener');
    globalThis.fetch = challenged();
    withSession();
    await render(<LoginScreen />);
    await fillAndSubmit('ada@example.com', 'correct horse battery');
    await screen.findByLabelText('Code of your application');

    let handled: boolean | null | undefined;
    await act(async () => {
      handled = listen.mock.calls.at(-1)?.[1]({} as never);
    });

    expect(handled).toBe(true);
    expect(screen.getByLabelText('Password')).toBeOnTheScreen();
    listen.mockRestore();
  });

  it.each([
    [['passkey'], /cannot use yet\. Sign in on the web/, false],
    [['passkey', 'recovery_code'], /Enter a recovery code, or sign in on the web/, true],
  ])('does not mislead an account with %j', async (methods, message, hasCodeField) => {
    globalThis.fetch = jest.fn(async () =>
      Response.json(
        { challenge: 'c', methods, expiresAt: '2027-01-01T00:05:00Z' },
        { status: 202 },
      ),
    ) as typeof globalThis.fetch;
    withSession();
    await render(<LoginScreen />);
    await fillAndSubmit('ada@example.com', 'correct horse battery');

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(screen.queryByLabelText('Recovery code') !== null).toBe(hasCodeField);
    expect(screen.queryByRole('button', { name: 'Verify' }) !== null).toBe(hasCodeField);
    expect(screen.getByRole('button', { name: 'Back to the password' })).toBeOnTheScreen();
  });

  it('shows the password on demand, without changing how it is typed', async () => {
    withSession();
    await render(<LoginScreen />);
    const password = () => screen.getByLabelText('Password').props;
    expect(password().secureTextEntry).toBe(true);

    await fireEvent.press(screen.getByRole('button', { name: 'Show the password' }));
    expect(password()).toMatchObject({ secureTextEntry: false, autoCapitalize: 'none' });
    expect(screen.getByRole('button', { name: 'Hide the password' })).toBeOnTheScreen();
  });

  it('names the server and opens the screen to change it', async () => {
    withSession();
    await render(<LoginScreen />);
    await fireEvent.press(screen.getByRole('button', { name: '10.0.2.2:8080' }));
    expect(mockRouter.push).toHaveBeenCalledWith('/server');
  });
});

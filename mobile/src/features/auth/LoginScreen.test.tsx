import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';

import { createAreaApi } from '@/api/client';
import { i18n } from '@/i18n';

import { LoginScreen } from './LoginScreen';
import { useSession } from './SessionProvider';

const mockRouter = { push: jest.fn() };
jest.mock('expo-router', () => ({ Stack: { Screen: () => null }, useRouter: () => mockRouter }));
jest.mock('./SessionProvider', () => ({ useSession: jest.fn() }));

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
});

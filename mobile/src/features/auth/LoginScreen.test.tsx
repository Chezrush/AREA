import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { BackHandler } from 'react-native';
import { Passkey } from 'react-native-passkey';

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
let mockAddress = 'https://area.example';
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: mockAddress, ready: true, setAddress: jest.fn() }),
}));
jest.mock('react-native-passkey', () => ({
  Passkey: { isSupported: jest.fn(), create: jest.fn(), get: jest.fn(), cancel: jest.fn() },
}));

const signIn = jest.fn(async (_token: string) => {});
const realFetch = globalThis.fetch;

/** Call after stubbing fetch: openapi-fetch keeps the fetch it finds when the client is created. */
function withSession(endedBecause: string | null = null) {
  jest.mocked(useSession).mockReturnValue({
    signedIn: false,
    sessionKey: {},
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
    mockAddress = 'https://area.example';
    jest.mocked(Passkey.isSupported).mockReset().mockReturnValue(true);
    jest.mocked(Passkey.get).mockReset();
    jest.mocked(Passkey.cancel).mockReset();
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

  /** A server that challenges with these methods; returns the bodies sent to the second step. */
  function passkeyServer(methods: string[], secondStepStatus = 200) {
    const sent: unknown[] = [];
    globalThis.fetch = jest.fn(async (input: RequestInfo | URL) => {
      const request = input as Request;
      if (request.url.endsWith('/passkey-options')) {
        return Response.json({ publicKey: { challenge: 'abc', rpId: 'area.example' } });
      }
      if (request.url.endsWith('/second-step')) {
        sent.push(await request.json());
        return Response.json(
          secondStepStatus === 200
            ? { user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' }
            : { code: 'auth.invalid_second_step' },
          { status: secondStepStatus },
        );
      }
      return Response.json(
        { challenge: 'c', methods, expiresAt: '2027-01-01T00:05:00Z' },
        { status: 202 },
      );
    }) as typeof globalThis.fetch;
    return sent;
  }

  async function toSecondStep() {
    withSession();
    await render(<LoginScreen />);
    await fillAndSubmit('ada@example.com', 'correct horse battery');
    await screen.findByRole('button', { name: 'Back to the password' });
  }

  it('signs in with a passkey of the phone', async () => {
    const sent = passkeyServer(['passkey', 'recovery_code']);
    jest.mocked(Passkey.get).mockResolvedValue({ id: 'key' } as never);
    await toSecondStep();

    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));

    await waitFor(() => expect(signIn).toHaveBeenCalledWith('session-token'));
    expect(sent).toEqual([
      { challenge: 'c', method: 'passkey', credential: { id: 'key' }, session: 'bearer' },
    ]);
  });

  it('says why the passkey was not used, and keeps the other methods', async () => {
    const sent = passkeyServer(['totp', 'passkey']);
    jest.mocked(Passkey.get).mockRejectedValue({ error: 'UserCancelled' });
    await toSecondStep();

    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));

    expect(await screen.findByText(/was cancelled or took too long/)).toBeOnTheScreen();
    expect(sent).toEqual([]);
    expect(
      screen.getByRole('button', { name: 'Use my authenticator application' }),
    ).toBeOnTheScreen();
  });

  it('says that a refused passkey was not accepted', async () => {
    passkeyServer(['passkey'], 401);
    jest.mocked(Passkey.get).mockResolvedValue({ id: 'key' } as never);
    await toSecondStep();

    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));

    expect(await screen.findByText(/This passkey was not accepted/)).toBeOnTheScreen();
    expect(signIn).not.toHaveBeenCalled();
  });

  it('sends nothing when the screen is left while the phone asks for the passkey', async () => {
    const sent = passkeyServer(['passkey']);
    let answer: (value: never) => void = () => {};
    jest.mocked(Passkey.get).mockReturnValue(
      new Promise((resolve) => {
        answer = resolve;
      }),
    );
    await toSecondStep();
    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));
    await waitFor(() => expect(Passkey.get).toHaveBeenCalled());

    await fireEvent.press(screen.getByRole('button', { name: 'Back to the password' }));
    await act(async () => answer({ id: 'key' } as never));

    expect(Passkey.cancel).toHaveBeenCalled();
    expect(sent).toEqual([]);
    expect(signIn).not.toHaveBeenCalled();
  });

  it('does not sign in when the screen is left before the server answers', async () => {
    let give: (response: Response) => void = () => {};
    let isAsked = false;
    passkeyServer(['passkey']);
    const other = globalThis.fetch;
    globalThis.fetch = jest.fn(async (input: RequestInfo | URL) => {
      if (!(input as Request).url.endsWith('/second-step')) return other(input);
      isAsked = true;
      return new Promise<Response>((resolve) => {
        give = resolve;
      });
    }) as typeof globalThis.fetch;
    jest.mocked(Passkey.get).mockResolvedValue({ id: 'key' } as never);
    await toSecondStep();
    await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));
    await waitFor(() => expect(isAsked).toBe(true));

    await fireEvent.press(screen.getByRole('button', { name: 'Back to the password' }));
    await act(async () =>
      give(Response.json({ user: {}, expiresAt: '2027-01-01T00:00:00Z', token: 'session-token' })),
    );

    expect(signIn).not.toHaveBeenCalled();
  });

  it.each([
    ['a phone without passkeys', false, 'https://area.example'],
    ['a server without https', true, 'http://192.168.1.20:8080'],
  ])('explains that %s cannot use the passkey', async (_case, isSupported, address) => {
    passkeyServer(['passkey', 'recovery_code']);
    jest.mocked(Passkey.isSupported).mockReturnValue(isSupported);
    mockAddress = address;
    await toSecondStep();

    expect(screen.getByRole('alert')).toHaveTextContent(/cannot be used.*Use another method/);
    expect(screen.queryByRole('button', { name: 'Use my passkey' })).toBeNull();
    expect(screen.getByLabelText('Recovery code')).toBeOnTheScreen();
  });

  it('sends an account with only a passkey to the web when the phone cannot use it', async () => {
    passkeyServer(['passkey']);
    mockAddress = 'http://10.0.2.2:8080';
    await toSecondStep();

    expect(screen.getByRole('alert')).toHaveTextContent(/Sign in on the web/);
    expect(screen.queryByRole('button', { name: 'Verify' })).toBeNull();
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
    mockAddress = 'http://10.0.2.2:8080';
    withSession();
    await render(<LoginScreen />);
    await fireEvent.press(screen.getByRole('button', { name: '10.0.2.2:8080' }));
    expect(mockRouter.push).toHaveBeenCalledWith('/server');
  });
});

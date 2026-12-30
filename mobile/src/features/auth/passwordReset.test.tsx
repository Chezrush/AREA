import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import { AccessibilityInfo, Platform } from 'react-native';

import { createAreaApi } from '@/api/client';
import { i18n } from '@/i18n';

import { ForgotPasswordScreen } from './ForgotPasswordScreen';
import { LoginScreen } from './LoginScreen';
import { resetTokenOf } from './passwordReset';
import { ResetPasswordScreen } from './ResetPasswordScreen';
import { useSession } from './SessionProvider';

const mockRouter = { push: jest.fn(), dismissTo: jest.fn() };
let mockFocus = () => {};
jest.mock('expo-router', () => ({
  // Kept, to give the screen the focus back as a navigation would.
  useFocusEffect: (effect: () => void) => {
    mockFocus = effect;
  },
  useRouter: () => mockRouter,
}));
jest.mock('./SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'https://area.example', ready: true, setAddress: jest.fn() }),
}));

const TOKEN = 'abcdefghijklmnopqrstuvwxyz0123456789';

/** Answers every call with `answer` and gives the requests received. */
function serverAnswers(answer: () => Response): Request[] {
  const requests: Request[] = [];
  globalThis.fetch = jest.fn(async (input: RequestInfo | URL) => {
    requests.push((input as Request).clone());
    return answer();
  }) as typeof globalThis.fetch;
  jest.mocked(useSession).mockReturnValue({
    signedIn: false,
    sessionKey: {},
    ready: true,
    api: createAreaApi('http://10.0.2.2:8080'),
    endedBecause: null,
    signIn: async () => {},
    signOut: async () => {},
  });
  return requests;
}

const refusal = (status: number, body: object, headers: Record<string, string> = {}) =>
  Response.json(body, {
    status,
    headers: { 'Content-Type': 'application/problem+json', ...headers },
  });

async function sendNewPassword(link: string, password: string) {
  await fireEvent.changeText(screen.getByLabelText('Link from the email'), link);
  await fireEvent.changeText(screen.getByLabelText('New password'), password);
  await fireEvent.press(screen.getByRole('button', { name: 'Change the password' }));
}

beforeEach(async () => {
  mockRouter.push.mockClear();
  mockRouter.dismissTo.mockClear();
  await i18n.changeLanguage('en');
});

describe('ForgotPasswordScreen', () => {
  it('gives the same confirmation whatever the address', async () => {
    const requests = serverAnswers(() => new Response(null, { status: 202 }));
    await render(<ForgotPasswordScreen />);

    await fireEvent.changeText(screen.getByLabelText('Email'), ' nobody@example.org ');
    await fireEvent.press(screen.getByRole('button', { name: 'Send the link' }));

    expect(
      await screen.findByText(
        'If an account exists for nobody@example.org, the link will arrive within a minute.',
      ),
    ).toBeOnTheScreen();
    expect(requests[0]?.headers.get('Accept-Language')).toBe('en');
    await fireEvent.press(screen.getByRole('button', { name: 'I have the link' }));
    expect(mockRouter.push).toHaveBeenCalledWith('/reset-password');
  });

  it('asks for an address before it sends anything', async () => {
    const requests = serverAnswers(() => new Response(null, { status: 202 }));
    await render(<ForgotPasswordScreen />);

    await fireEvent.press(screen.getByRole('button', { name: 'Send the link' }));

    expect(await screen.findByText(/Fill in this field\./)).toBeOnTheScreen();
    expect(requests).toHaveLength(0);
  });

  it('says that too many links were asked for', async () => {
    serverAnswers(() => refusal(429, { code: 'auth.rate_limited' }));
    await render(<ForgotPasswordScreen />);

    await fireEvent.changeText(screen.getByLabelText('Email'), 'ada@example.org');
    await fireEvent.press(screen.getByRole('button', { name: 'Send the link' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/Too many attempts/);
  });
});

describe('ResetPasswordScreen', () => {
  it('changes the password with the pasted link, then leads to the login', async () => {
    const requests = serverAnswers(() => new Response(null, { status: 204 }));
    await render(<ResetPasswordScreen />);

    await sendNewPassword(`http://area.test/reset-password#token=${TOKEN}`, 'a new passphrase');

    expect(await screen.findByText(/Your password is changed/)).toBeOnTheScreen();
    expect(await requests[0]?.json()).toEqual({ token: TOKEN, password: 'a new passphrase' });
    await fireEvent.press(screen.getByRole('button', { name: 'Log in' }));
    expect(mockRouter.dismissTo).toHaveBeenCalledWith('/login');
  });

  it('refuses what is not a link before it sends anything', async () => {
    const requests = serverAnswers(() => new Response(null, { status: 204 }));
    await render(<ResetPasswordScreen />);

    await sendNewPassword('hello', 'a new passphrase');

    expect(await screen.findByText(/expected format/)).toBeOnTheScreen();
    expect(requests).toHaveLength(0);
  });

  it('offers a new link when this one is used or expired', async () => {
    serverAnswers(() => refusal(422, { code: 'auth.invalid_reset_token' }));
    await render(<ResetPasswordScreen />);

    await sendNewPassword(TOKEN, 'a new passphrase');

    expect(await screen.findByRole('alert')).toHaveTextContent(/expired or was already used/);
    await fireEvent.press(screen.getByRole('link', { name: 'Ask for a new link' }));
    expect(mockRouter.dismissTo).toHaveBeenCalledWith('/forgot-password');
  });

  it('puts a short password on its field', async () => {
    serverAnswers(() =>
      refusal(422, {
        code: 'request.validation_failed',
        errors: [{ field: '/password', code: 'validation.too_short' }],
      }),
    );
    await render(<ResetPasswordScreen />);

    await sendNewPassword(TOKEN, 'short');

    expect(await screen.findByText(/Use at least 12 characters\./)).toBeOnTheScreen();
  });
});

describe('LoginScreen past the limit', () => {
  it('counts the wait down, then gives the button back', async () => {
    jest.useFakeTimers();
    serverAnswers(() => refusal(429, { code: 'auth.rate_limited' }, { 'Retry-After': '90' }));
    await render(<LoginScreen />);

    await fireEvent.changeText(screen.getByLabelText('Email'), 'ada@example.org');
    await fireEvent.changeText(screen.getByLabelText('Password'), 'a long password');
    await fireEvent.press(screen.getByRole('button', { name: 'Log in' }));

    expect(await screen.findByText(/Try again in 2 min/)).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeDisabled();
    expect(screen.queryByRole('alert')).not.toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('link', { name: 'Forgot your password?' }));
    expect(mockRouter.push).toHaveBeenCalledWith('/forgot-password');

    await act(async () => {
      await jest.advanceTimersByTimeAsync(95_000);
    });

    expect(screen.queryByText(/Try again in/)).not.toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled();
    jest.useRealTimers();
  });
});

describe('LoginScreen locked, then left', () => {
  async function lock() {
    serverAnswers(() => refusal(429, { code: 'auth.rate_limited' }, { 'Retry-After': '600' }));
    await render(<LoginScreen />);
    await fireEvent.changeText(screen.getByLabelText('Email'), 'ada@example.org');
    await fireEvent.changeText(screen.getByLabelText('Password'), 'a long password');
    await fireEvent.press(screen.getByRole('button', { name: 'Log in' }));
    expect(await screen.findByText(/Try again in 10 min/)).toBeOnTheScreen();
  }

  const expectUnlocked = () => {
    expect(screen.queryByText(/Try again in/)).not.toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled();
  };

  it('gives the button back when it gets the focus again, after a reset', async () => {
    await lock();

    await act(async () => mockFocus());

    expectUnlocked();
  });

  it('gives the button back for another address', async () => {
    await lock();

    await fireEvent.changeText(screen.getByLabelText('Email'), 'grace@example.org');

    expectUnlocked();
  });
});

describe('the confirmation of a reset', () => {
  it.each([
    ['ios', 1],
    ['android', 0],
  ] as const)('is announced on %s by one means only', async (os, announcements) => {
    const platform = jest.replaceProperty(Platform, 'OS', os);
    const announce = jest.spyOn(AccessibilityInfo, 'announceForAccessibility');
    announce.mockClear();
    serverAnswers(() => new Response(null, { status: 204 }));
    await render(<ResetPasswordScreen />);

    await sendNewPassword(TOKEN, 'a new passphrase');

    expect(await screen.findByText(/Your password is changed/)).toBeOnTheScreen();
    // The button also says that the request runs.
    const said = announce.mock.calls.filter(([text]) => text.startsWith('Your password'));
    expect(said).toHaveLength(announcements);
    platform.restore();
    announce.mockRestore();
  });
});

describe('resetTokenOf', () => {
  it.each([
    [`https://area.test/reset-password#token=${TOKEN}`, TOKEN],
    [` ${TOKEN}\n`, TOKEN],
    ['https://area.test/reset-password', null],
    ['', null],
  ])('reads %j', (pasted, token) => {
    expect(resetTokenOf(pasted)).toBe(token);
  });
});

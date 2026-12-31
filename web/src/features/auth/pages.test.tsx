import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerAuth, noContent, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

afterEach(() => {
  vi.unstubAllGlobals();
  Reflect.deleteProperty(navigator, 'credentials');
});

const visitor = problem(401, 'auth.unauthenticated');
const session = () => Response.json({ user: ada, expiresAt: '2027-01-13T10:00:00Z' });
const heading = (name: string) => screen.findByRole('heading', { level: 1, name });

async function fillAndSend(button: string) {
  const user = userEvent.setup();
  await user.type(screen.getByLabelText('Email'), ada.email);
  await user.type(screen.getByLabelText('Password'), 'a long password');
  await user.click(screen.getByRole('button', { name: button }));
}

describe('LoginPage', () => {
  it('opens the session and goes back to the page that was asked for', async () => {
    answerAuth({ me: visitor, login: session });
    const router = renderAt({ pathname: '/login', state: { from: '/workflows?page=2' } });

    await fillAndSend('Log in');

    await waitFor(() => expect(router.state.location.pathname).toBe('/workflows'));
    expect(router.state.location.search).toBe('?page=2');
  });

  it.each([
    ['auth.invalid_credentials', 401, /email or the password is wrong/],
    ['auth.email_not_confirmed', 403, /not confirmed yet/],
    ['auth.rate_limited', 429, /Too many attempts/],
  ])('explains %s and stays on the page', async (code, status, message) => {
    answerAuth({ me: visitor, login: problem(status, code) });
    const router = renderAt('/login');

    await fillAndSend('Log in');

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(router.state.location.pathname).toBe('/login');
  });

  it('tells a staff account without an authenticator application that it cannot sign in', async () => {
    const enrolment = { challenge: 'c', methods: [], expiresAt: '2027-01-13T10:05:00Z' };
    answerAuth({
      me: visitor,
      login: () => Response.json({ ...enrolment, enrolmentRequired: true }, { status: 202 }),
    });
    const router = renderAt('/login');

    await fillAndSend('Log in');

    expect(await screen.findByRole('alert')).toHaveTextContent(/no authenticator application yet/);
    expect(screen.getByLabelText('Email')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
  });

  it('sends a user who is already logged in to their workflows', async () => {
    answerAuth({ me: () => Response.json(ada) });
    renderAt('/login');

    expect(await heading('My workflows')).toBeInTheDocument();
  });
});

describe('LoginPage with a second factor', () => {
  const challenge = () =>
    Response.json(
      { challenge: 'c', methods: ['totp', 'recovery_code'], expiresAt: '2027-01-13T10:05:00Z' },
      { status: 202 },
    );

  async function reachSecondStep(secondStep: () => Response) {
    const requests = answerAuth({ me: visitor, login: challenge, 'login/second-step': secondStep });
    const router = renderAt('/login');
    await fillAndSend('Log in');
    expect(await heading('Second step')).toBeInTheDocument();
    return { requests, router, user: userEvent.setup() };
  }

  it('asks for the code, then opens the session', async () => {
    const { requests, router, user } = await reachSecondStep(session);
    const field = screen.getByLabelText('Code of your application');
    expect(field).toHaveFocus();

    await user.type(field, '123456{Enter}');

    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
    const sent = requests.find(({ url }) => url.endsWith('/second-step'));
    expect(await sent?.json()).toEqual({
      challenge: 'c',
      method: 'totp',
      code: '123456',
      session: 'cookie',
    });
  });

  it('links a refused recovery code to its field', async () => {
    const { user } = await reachSecondStep(problem(401, 'auth.invalid_second_step'));
    await user.click(screen.getByRole('button', { name: 'Use a recovery code' }));
    await user.click(screen.getByRole('button', { name: 'Verify' }));
    const field = screen.getByLabelText('Recovery code');
    expect(field).toHaveAccessibleDescription(/Fill in this field/);

    await user.type(field, 'AAAA{Enter}');

    await waitFor(() => expect(field).toHaveAccessibleDescription(/already used/));
    expect(field).toBeInvalid();
  });

  it('goes back to the password when the challenge is over', async () => {
    const { user } = await reachSecondStep(problem(401, 'auth.challenge_expired'));

    await user.type(screen.getByLabelText('Code of your application'), '123456{Enter}');

    expect(await screen.findByRole('alert')).toHaveTextContent(/Enter your password again/);
    expect(screen.getByLabelText('Email')).toHaveFocus();
  });

  it('gives the focus to the email when the user goes back to the password', async () => {
    const { user } = await reachSecondStep(session);

    await user.click(screen.getByRole('button', { name: 'Back to the password' }));

    expect(screen.getByLabelText('Email')).toHaveFocus();
  });
});

describe('LoginPage with a passkey', () => {
  const challenge = (methods: string[]) => () =>
    Response.json({ challenge: 'c', methods, expiresAt: '2027-01-13T10:05:00Z' }, { status: 202 });
  const options = () =>
    Response.json({ publicKey: { challenge: 'abc' }, expiresAt: '2027-01-13T10:05:00Z' });

  /** The browser of the test has no WebAuthn: this one answers with `get`. */
  function browser(get: (options: { signal: AbortSignal }) => Promise<unknown>) {
    vi.stubGlobal('PublicKeyCredential', { parseRequestOptionsFromJSON: (value: object) => value });
    Object.defineProperty(navigator, 'credentials', { configurable: true, value: { get } });
  }

  async function reachSecondStep(methods: string[], secondStep: () => Response = session) {
    const requests = answerAuth({
      me: visitor,
      login: challenge(methods),
      'login/passkey-options': options,
      'login/second-step': secondStep,
    });
    const router = renderAt('/login');
    await fillAndSend('Log in');
    expect(await heading('Second step')).toBeInTheDocument();
    return { requests, router, user: userEvent.setup() };
  }

  const assertion = () => Promise.resolve({ toJSON: () => ({ id: 'abc' }) });

  it('signs in an account whose only factor is a passkey', async () => {
    browser(assertion);
    const { requests, router, user } = await reachSecondStep(['passkey']);
    const button = screen.getByRole('button', { name: 'Use my passkey' });
    expect(button).toHaveFocus();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /recovery code/ })).not.toBeInTheDocument();

    await user.click(button);

    await waitFor(() => expect(router.state.location.pathname).toBe('/'));
    const sent = requests.find(({ url }) => url.endsWith('/second-step'));
    expect(await sent?.json()).toEqual({
      challenge: 'c',
      method: 'passkey',
      credential: { id: 'abc' },
      session: 'cookie',
    });
  });

  it.each([
    [
      'a cancelled request',
      () => Promise.reject(new DOMException('no', 'NotAllowedError')),
      /cancelled/,
    ],
    ['a refused passkey', assertion, /was not accepted/],
  ])('explains %s and offers the other methods', async (_, get, message) => {
    browser(get);
    const { user } = await reachSecondStep(
      ['totp', 'passkey'],
      problem(401, 'auth.invalid_second_step'),
    );
    await user.click(screen.getByRole('button', { name: 'Use a passkey' }));

    await user.click(screen.getByRole('button', { name: 'Use my passkey' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    await user.click(screen.getByRole('button', { name: 'Use my authenticator application' }));
    expect(screen.getByLabelText('Code of your application')).toHaveFocus();
  });

  it.each(['Use my authenticator application', 'Back to the password'])(
    'aborts the pending request on "%s"',
    async (leave) => {
      let signal: AbortSignal | undefined;
      browser(
        (options) =>
          new Promise((_, reject) => {
            signal = options.signal;
            signal.addEventListener('abort', () => reject(new DOMException('', 'AbortError')));
          }),
      );
      const { requests, user } = await reachSecondStep(['totp', 'passkey']);
      await user.click(screen.getByRole('button', { name: 'Use a passkey' }));
      await user.click(screen.getByRole('button', { name: 'Use my passkey' }));
      await waitFor(() => expect(signal).toBeDefined());

      await user.click(screen.getByRole('button', { name: leave }));

      expect(signal?.aborted).toBe(true);
      expect(screen.queryByRole('alert')).not.toBeInTheDocument();
      expect(requests.some(({ url }) => url.endsWith('/second-step'))).toBe(false);
    },
  );

  it('hides the passkey on a browser without WebAuthn, where the code still works', async () => {
    const { requests, user } = await reachSecondStep(['passkey', 'recovery_code']);
    expect(screen.queryByRole('button', { name: /passkey/i })).not.toBeInTheDocument();
    expect(screen.getByText(/cannot use passkeys/)).toBeInTheDocument();

    await user.type(screen.getByLabelText('Recovery code'), 'AAAA-BBBB-CCCC-DDDD');
    await user.click(screen.getByRole('button', { name: 'Verify' }));

    await waitFor(() =>
      expect(requests.some(({ url }) => url.endsWith('/second-step'))).toBe(true),
    );
  });

  it('only says why when the passkey was the single method, in French too', async () => {
    await reachSecondStep(['passkey']);
    expect(screen.getByRole('button', { name: 'Back to the password' })).toHaveFocus();
    expect(screen.getByRole('alert')).toHaveTextContent(/cannot use passkeys/);
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();

    await act(() => i18n.changeLanguage('fr'));
    expect(screen.getByRole('alert')).toHaveTextContent(/ne sait pas utiliser les passkeys/);
    expect(screen.getByRole('button', { name: 'Revenir au mot de passe' })).toBeInTheDocument();
  });
});

describe('RegisterPage', () => {
  it('creates the account, then says which mailbox to open', async () => {
    answerAuth({ me: visitor, register: () => Response.json(ada, { status: 201 }) });
    renderAt('/register');

    await fillAndSend('Create my account');

    expect(await heading('Check your email')).toHaveFocus();
    expect(screen.getByText(/ada@example.com/)).toBeInTheDocument();
    await waitFor(() => expect(document.title).toBe('Check your email · AREA'));
  });

  it('shows on its field the value that the server refuses', async () => {
    answerAuth({
      me: visitor,
      register: problem(422, 'request.validation_failed', [
        { field: '/email', code: 'auth.email_taken', message: '' },
      ]),
    });
    renderAt('/register');

    await fillAndSend('Create my account');

    await waitFor(() => expect(screen.getByLabelText('Email')).toBeInvalid());
    expect(screen.getByLabelText('Email')).toHaveAccessibleDescription(/already uses this email/);
  });
});

describe('ConfirmEmailPage', () => {
  it('removes the token from the address, then confirms on request only', async () => {
    const user = userEvent.setup();
    const requests = answerAuth({ me: visitor, confirm: noContent });
    const sent = () => requests.filter(({ method }) => method === 'POST');
    const router = renderAt('/confirm-email#token=a-token');

    await waitFor(() => expect(router.state.location.hash).toBe(''));
    expect(sent()).toHaveLength(0);
    await user.type(screen.getByLabelText('Password'), 'correct horse');
    await user.click(screen.getByRole('button', { name: 'Confirm my account' }));

    expect(await heading('Account confirmed')).toHaveFocus();
    expect(await sent()[0]?.json()).toEqual({ token: 'a-token', password: 'correct horse' });
    const main = within(screen.getByRole('main'));
    expect(main.getByRole('link', { name: 'Log in' })).toHaveAttribute('href', '/login');
  });

  it('explains a link that was already used', async () => {
    const user = userEvent.setup();
    answerAuth({ confirm: problem(422, 'auth.invalid_confirmation_token') });
    renderAt('/confirm-email#token=old');

    await user.click(screen.getByRole('button', { name: 'Confirm my account' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/was already used/);
  });

  it('links a wrong password to its field and keeps the form', async () => {
    const user = userEvent.setup();
    answerAuth({
      confirm: problem(422, 'request.validation_failed', [
        { field: '/password', code: 'auth.invalid_credentials' },
      ]),
    });
    renderAt('/confirm-email#token=a-token');

    await user.type(screen.getByLabelText('Password'), 'wrong password');
    await user.click(screen.getByRole('button', { name: 'Confirm my account' }));

    const field = screen.getByLabelText('Password');
    await waitFor(() => expect(field).toBeInvalid());
    expect(field).toHaveAccessibleDescription(/not the password chosen at registration/);
    expect(field).toHaveFocus();
  });

  it('explains an address without a token, in French too', async () => {
    renderAt('/confirm-email');
    expect(screen.getByRole('alert')).toHaveTextContent(/This link is not valid/);
    expect(screen.queryByRole('button', { name: 'Confirm my account' })).not.toBeInTheDocument();

    await act(() => i18n.changeLanguage('fr'));

    expect(screen.getByRole('alert')).toHaveTextContent(/Ce lien n'est pas valide/);
  });
});

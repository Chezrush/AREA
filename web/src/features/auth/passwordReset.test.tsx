import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { answerAuth, noContent, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const visitor = problem(401, 'auth.unauthenticated');
const accepted = () => new Response(null, { status: 202 });
const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const limited = (seconds: number) => () =>
  Response.json(
    { type: 'about:blank', title: '', status: 429, code: 'auth.rate_limited' },
    { status: 429, headers: { 'Retry-After': String(seconds) } },
  );

describe('ForgotPasswordPage', () => {
  it('is linked from the login page', async () => {
    answerAuth({ me: visitor });
    const router = renderAt('/login');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('link', { name: 'Forgot your password?' }));

    expect(await heading('New password')).toHaveFocus();
    expect(router.state.location.pathname).toBe('/forgot-password');
  });

  it('gives the same confirmation whatever the address', async () => {
    const requests = answerAuth({ me: visitor, 'password-resets': accepted });
    renderAt('/forgot-password');
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText('Email'), 'nobody@example.org{Enter}');

    expect(
      await screen.findByText(
        'If an account exists for nobody@example.org, the link will arrive within a minute.',
      ),
    ).toBeInTheDocument();
    const sent = requests.find((request) => request.url.endsWith('/password-resets'));
    expect(sent?.headers.get('Accept-Language')).toBe('en');
    expect(await sent?.json()).toEqual({ email: 'nobody@example.org' });
  });

  it('asks for an address before it sends anything', async () => {
    const requests = answerAuth({ me: visitor });
    renderAt('/forgot-password');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Send the link' }));

    const field = screen.getByLabelText('Email');
    expect(field).toHaveFocus();
    expect(field).toHaveAccessibleDescription('Fill in this field.');
    expect(requests.some((request) => request.method === 'POST')).toBe(false);
  });

  it('says that too many links were asked for', async () => {
    answerAuth({ me: visitor, 'password-resets': limited(60) });
    renderAt('/forgot-password');
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText('Email'), `${ada.email}{Enter}`);

    expect(await screen.findByRole('alert')).toHaveTextContent('Too many attempts');
  });
});

describe('ResetPasswordPage', () => {
  async function send(password: string) {
    const user = userEvent.setup();
    await user.type(await screen.findByLabelText('New password'), `${password}{Enter}`);
  }

  it('changes the password, then asks to log in', async () => {
    const requests = answerAuth({ me: visitor, 'password-resets/confirm': noContent });
    const router = renderAt('/reset-password#token=tok-123');
    expect(await screen.findByLabelText('New password')).toHaveAccessibleDescription(
      'At least 12 characters',
    );
    await waitFor(() => expect(router.state.location.hash).toBe(''));

    await send('a brand new passphrase');

    expect(
      await screen.findByText('Your password is changed. Log in with the new one.'),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
    const sent = requests.find((request) => request.url.endsWith('/confirm'));
    expect(await sent?.json()).toEqual({ token: 'tok-123', password: 'a brand new passphrase' });
  });

  it('puts a short password on its field and keeps the link', async () => {
    const refused = problem(422, 'request.validation_failed', [
      { field: '/password', code: 'validation.too_short' },
    ]);
    answerAuth({ me: visitor, 'password-resets/confirm': refused });
    renderAt('/reset-password#token=tok-123');

    await send('short');

    const field = screen.getByLabelText('New password');
    await waitFor(() => expect(field).toHaveFocus());
    expect(field).toHaveAccessibleDescription(/Use at least 12 characters./);
  });

  it('takes the token of a second link opened in the same tab', async () => {
    let calls = 0;
    const requests = answerAuth({
      me: visitor,
      'password-resets/confirm': () => {
        calls += 1;
        return calls === 1 ? problem(422, 'auth.invalid_reset_token')() : noContent();
      },
    });
    const router = renderAt('/reset-password#token=old');
    await send('a brand new passphrase');
    expect(await screen.findByRole('alert')).toBeInTheDocument();

    await act(async () => {
      await router.navigate('/reset-password#token=new');
    });
    await send('a brand new passphrase');

    expect(await screen.findByText(/Your password is changed/)).toBeInTheDocument();
    const sent = requests.filter((request) => request.url.endsWith('/confirm')).at(-1);
    expect(await sent?.json()).toMatchObject({ token: 'new' });
  });

  it.each([
    ['without a token', '/reset-password', false],
    ['with a used or expired token', '/reset-password#token=old', true],
  ])('offers a new link %s', async (_name, address, sends) => {
    answerAuth({
      me: visitor,
      'password-resets/confirm': problem(422, 'auth.invalid_reset_token'),
    });
    renderAt(address);
    if (sends) await send('a brand new passphrase');

    expect(await screen.findByRole('alert')).toHaveTextContent('has expired or was already used');
    expect(screen.getByRole('link', { name: 'Ask for a new link' })).toHaveAttribute(
      'href',
      '/forgot-password',
    );
    expect(screen.queryByLabelText('New password')).not.toBeInTheDocument();
  });
});

describe('LoginPage past the limit', () => {
  it('counts the wait down, offers a new password and gives the button back', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    answerAuth({ me: visitor, login: limited(90) });
    renderAt('/login');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });

    await user.type(await screen.findByLabelText('Email'), ada.email);
    await user.type(screen.getByLabelText('Password'), 'a long password');
    await user.click(screen.getByRole('button', { name: 'Log in' }));

    const notice = await screen.findByText(/Try again in 2 min/);
    expect(notice.closest('[role="status"]')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Choose a new password' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeDisabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(45_000));
    expect(screen.getByText(/Try again in 1 min/)).toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(50_000));
    expect(screen.getByText('You can try again now.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled();
  });

  it('gives the button back for another address', async () => {
    answerAuth({ me: visitor, login: limited(600) });
    renderAt('/login');
    const user = userEvent.setup();

    await user.type(await screen.findByLabelText('Email'), ada.email);
    await user.type(screen.getByLabelText('Password'), 'a long password');
    await user.click(screen.getByRole('button', { name: 'Log in' }));
    expect(await screen.findByText(/Try again in 10 min/)).toBeInTheDocument();

    await user.type(screen.getByLabelText('Email'), 'x');

    expect(screen.queryByText(/Try again in/)).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled();
  });
});

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { answerAuth, noContent, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const visitor = problem(401, 'auth.unauthenticated');
const loggedIn = () => Response.json(ada);
const unavailable = () => new Response('Bad Gateway', { status: 502 });
const heading = (name: string, timeout = 1000) =>
  screen.findByRole('heading', { level: 1, name }, { timeout });

const accountButton = () => screen.findByRole('button', { name: /^Account/ });

/** Server that remembers who is logged in, as the real one does. */
function answerWithSession(isLoggedIn: boolean) {
  let me = isLoggedIn ? loggedIn : visitor;
  answerAuth({
    me: () => me(),
    login: () => {
      me = loggedIn;
      return Response.json({ user: ada, expiresAt: '2027-01-13T10:00:00Z' });
    },
    logout: () => {
      me = visitor;
      return noContent();
    },
  });
}

describe('routing', () => {
  it('opens the workflows of a logged-in user', async () => {
    answerAuth({ me: loggedIn });
    renderAt('/');

    expect(screen.getByRole('status')).toHaveTextContent('Loading…');
    expect(await heading('My workflows')).toBeInTheDocument();
    await waitFor(() => expect(document.title).toBe('My workflows · AREA'));
  });

  it('shows the not-found page on an unknown address, even to a visitor', async () => {
    answerAuth({ me: visitor });
    renderAt('/does-not-exist');

    expect(await heading('Page not found')).toBeInTheDocument();
    await waitFor(() => expect(document.title).toBe('Page not found · AREA'));
  });

  it('moves focus to the new page heading after a navigation', async () => {
    const user = userEvent.setup();
    answerAuth({ me: loggedIn });
    renderAt('/does-not-exist');
    await accountButton();

    await user.click(screen.getByRole('link', { name: 'Back to home' }));

    expect(await heading('My workflows')).toHaveFocus();
  });
});

describe('protected pages', () => {
  it('asks a visitor to log in, then comes back to the page', async () => {
    const user = userEvent.setup();
    answerWithSession(false);
    const router = renderAt('/workflows?tab=recent');

    expect(await heading('Log in')).toBeInTheDocument();
    await user.type(screen.getByLabelText('Email'), ada.email);
    await user.type(screen.getByLabelText('Password'), 'a long password{Enter}');

    const workflows = await heading('My workflows');
    await waitFor(() => expect(workflows).toHaveFocus());
    expect(router.state.location.search).toBe('?tab=recent');
    expect(await accountButton()).toBeInTheDocument();
  });

  it('does not take the user for a visitor when the server is down, and can retry', async () => {
    const user = userEvent.setup();
    answerAuth({ me: unavailable });
    const router = renderAt('/');

    expect(await heading('We cannot check your session', 3000)).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
    answerAuth({ me: loggedIn });
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await heading('My workflows')).toBeInTheDocument();
  });
});

describe('header', () => {
  it('offers a visitor to log in or to create an account', async () => {
    answerAuth({ me: visitor });
    renderAt('/confirm-email');

    const nav = within(await screen.findByRole('navigation', { name: 'Main navigation' }));
    expect(await nav.findByRole('link', { name: 'Log in' })).toHaveAttribute('href', '/login');
    expect(nav.getByRole('link', { name: 'Create an account' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Language/ })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^Account/ })).not.toBeInTheDocument();
  });

  it('keeps the navigation and the account of a user who opens a confirmation link', async () => {
    answerAuth({ me: loggedIn });
    renderAt('/confirm-email#token=t');

    expect(await accountButton()).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'My workflows' })).toBeInTheDocument();
    expect(screen.getAllByRole('main')).toHaveLength(1);
    expect(await heading('Confirm your account')).toBeInTheDocument();
  });

  it('starts with a link that skips the header', async () => {
    const user = userEvent.setup();
    answerAuth({ me: visitor });
    renderAt('/login');
    await heading('Log in');

    act(() => (document.activeElement as HTMLElement).blur());
    await user.tab();

    const skip = screen.getByRole('link', { name: 'Skip to content' });
    expect(skip).toHaveFocus();
    expect(skip).toHaveAttribute('href', `#${screen.getByRole('main').id}`);
  });

  it('marks the current section, and tells it apart from the current page', async () => {
    answerAuth({ me: loggedIn });
    renderAt('/workflows/new');

    const section = await screen.findByRole('link', { name: 'My workflows' });
    expect(section).toHaveAttribute('aria-current', 'true');
    expect(screen.getByRole('link', { name: 'Services' })).not.toHaveAttribute('aria-current');

    await userEvent.setup().click(section);
    expect(section).toHaveAttribute('aria-current', 'page');
  });

  it('opens the account panel with the keyboard, changes the language and gives focus back', async () => {
    const user = userEvent.setup();
    answerAuth({ me: loggedIn });
    renderAt('/workflows');
    const account = await accountButton();

    account.focus();
    await user.keyboard('{Enter}');
    const panel = screen.getByRole('dialog', { name: 'Account' });
    expect(within(panel).getByText(`Logged in as ${ada.email}`)).toBeInTheDocument();

    await user.click(within(panel).getByRole('button', { name: /Language/ }));
    await user.click(screen.getByRole('option', { name: 'Français' }));
    expect(within(panel).getByRole('button', { name: 'Se déconnecter' })).toBeInTheDocument();
    // The list gives the focus back to its button later: Escape sent before that closes nothing.
    await waitFor(() =>
      expect(within(panel).getByRole('button', { name: /Langue/ })).toHaveFocus(),
    );

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    // React Aria gives the focus back on the next frame.
    await waitFor(() => expect(account).toHaveFocus());
  });

  it('logs out, and does not keep the page for the next user', async () => {
    const user = userEvent.setup();
    answerWithSession(true);
    const router = renderAt('/');

    await user.click(await accountButton());
    await user.click(screen.getByRole('button', { name: 'Log out' }));

    const login = await heading('Log in');
    await waitFor(() => expect(login).toHaveFocus());
    expect(screen.queryByRole('button', { name: /^Account/ })).not.toBeInTheDocument();
    await waitFor(() => expect(router.state.location.state).toBeNull());
  });

  it('says when the logout failed, and keeps the user logged in', async () => {
    const user = userEvent.setup();
    answerAuth({ me: loggedIn, logout: unavailable });
    renderAt('/');

    await user.click(await accountButton());
    await user.click(screen.getByRole('button', { name: 'Log out' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/not available right now/);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    const account = await accountButton();
    await waitFor(() => expect(account).toHaveFocus());
  });
});

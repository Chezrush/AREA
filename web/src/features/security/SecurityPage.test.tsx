import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerApi, noContent, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const at = '2026-12-13T10:00:00Z';
const laptop = { id: 'p1', name: 'Laptop', createdAt: at, lastUsedAt: at, synced: true };
const key = { id: 'p2', name: 'Key', createdAt: at, synced: false };
const factors = (passkeys: object[] = [laptop, key], totp = false) => ({
  passkeys,
  totp: { enabled: totp },
  recoveryCodes: { remaining: 10 },
});
const codes = ['AAAA-AAAA-AAAA-AAAA', 'BBBB-BBBB-BBBB-BBBB'];
const expiresAt = '2027-01-13T10:05:00Z';
const options = () => Response.json({ publicKey: { challenge: 'abc' }, expiresAt });
const registered = (recoveryCodes?: string[]) => () =>
  Response.json({ passkey: { ...key, name: 'Phone' }, recoveryCodes }, { status: 201 });
const stale = problem(403, 'auth.reauthentication_required');
const confirmed = () => Response.json({ reauthenticatedUntil: expiresAt });

/** Gives each answer in turn, then the last one again. */
function inTurn(...answers: (() => Response)[]) {
  return () => ((answers.length > 1 ? answers.shift() : answers[0]) as () => Response)();
}

/** An answer of the server that waits to be given. */
function held() {
  let release: (response: Response) => void = () => {};
  const promise = new Promise<Response>((resolve) => {
    release = resolve;
  });
  return { release, answer: () => promise as unknown as Response };
}

type Ask = (options: { signal: AbortSignal }) => Promise<unknown>;
const credential: Ask = async () => ({ toJSON: () => ({ id: 'abc' }) });
const refuse =
  (name: string): Ask =>
  async () => {
    throw new DOMException('refused', name);
  };

/** The browser of the test has no WebAuthn: this one answers with `create` and `get`. */
function browser({ create = credential, get = credential } = {}) {
  vi.stubGlobal('PublicKeyCredential', {
    parseCreationOptionsFromJSON: (value: object) => value,
    parseRequestOptionsFromJSON: (value: object) => value,
  });
  Object.defineProperty(navigator, 'credentials', { configurable: true, value: { create, get } });
}

beforeEach(() => {
  vi.stubGlobal('PublicKeyCredential', undefined);
});

async function open(routes: Record<string, () => Response> = {}) {
  const requests = answerApi({
    '/v1/auth/me': () => Response.json(ada),
    '/v1/auth/factors': () => Response.json(factors()),
    'POST /v1/auth/factors/passkeys/options': options,
    'POST /v1/auth/factors/passkeys': registered(),
    ...routes,
  });
  const router = renderAt('/settings/security');
  await screen.findByRole('heading', { level: 2, name: 'Passkeys' });
  const sent = (method: string, path: string) =>
    requests.filter((request) => request.method === method && request.url.endsWith(path));
  return { requests, router, sent, user: userEvent.setup() };
}

async function add(user: ReturnType<typeof userEvent.setup>, name = 'Phone') {
  await user.type(screen.getByRole('textbox', { name: /Name of the passkey/ }), name);
  await user.click(screen.getByRole('button', { name: 'Add a passkey' }));
}

describe('SecurityPage', () => {
  it('lists the passkeys with their dates, and says which are synced', async () => {
    browser();
    await open();

    const [first, second] = within(
      screen.getByRole('list', { name: 'Your passkeys' }),
    ).getAllByRole('listitem');
    expect(first).toHaveTextContent('Laptop');
    expect(first).toHaveTextContent('Added on Dec 13, 2026 · Last used on Dec 13, 2026');
    expect(first).toHaveTextContent('Synced across your devices');
    expect(second).toHaveTextContent('Never used');
    expect(second).not.toHaveTextContent('Synced');
    expect(document.title).toBe('Security · AREA');
  });

  it('is reached from the account panel, which then closes', async () => {
    answerApi({
      '/v1/auth/me': () => Response.json(ada),
      '/v1/auth/factors': () => Response.json(factors([])),
      '/v1/workflows': () => Response.json({ items: [] }),
      '/about.json': () => Response.json({ server: { services: [] } }),
    });
    const router = renderAt('/workflows');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: /^Account/ }));
    await user.click(screen.getByRole('link', { name: 'Security' }));

    await screen.findByText('You have no passkey yet.');
    expect(router.state.location.pathname).toBe('/settings/security');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('offers to try again when the factors cannot be loaded', async () => {
    const requests = answerApi({
      '/v1/auth/me': () => Response.json(ada),
      // The query tries twice by itself before it gives up.
      '/v1/auth/factors': inTurn(
        problem(503, 'server.unavailable'),
        problem(503, 'server.unavailable'),
        () => Response.json(factors([])),
      ),
    });
    renderAt('/settings/security');
    const user = userEvent.setup();

    await user.click(await screen.findByRole('button', { name: 'Try again' }, { timeout: 5000 }));

    expect(await screen.findByText('You have no passkey yet.')).toBeInTheDocument();
    expect(requests.filter(({ url }) => url.endsWith('/factors'))).toHaveLength(3);
  });

  it('adds a named passkey', async () => {
    browser();
    const { sent, user } = await open();

    await add(user, '  Phone ');

    expect(await screen.findByText('The passkey “Phone” is added.')).toBeInTheDocument();
    const [request] = sent('POST', '/passkeys');
    expect(await request?.json()).toEqual({ name: 'Phone', credential: { id: 'abc' } });
    expect(screen.getByRole('textbox', { name: /Name of the passkey/ })).toHaveValue('');
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
  });

  it('shows the recovery codes once, until the user says they are saved', async () => {
    browser();
    const { router, user } = await open({ 'POST /v1/auth/factors/passkeys': registered(codes) });

    await add(user);

    const dialog = await screen.findByRole('alertdialog', { name: 'Your recovery codes' });
    expect(within(dialog).getByRole('list', { name: 'Recovery codes' })).toHaveTextContent(
      codes.join(''),
    );
    await user.keyboard('{Escape}');
    await act(() => router.navigate('/workflows'));
    expect(screen.getByRole('alertdialog')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/settings/security');

    await user.click(within(dialog).getByRole('button', { name: 'Copy the codes' }));
    expect(await navigator.clipboard.readText()).toBe(codes.join('\n'));
    expect(within(dialog).getByRole('button', { name: 'Codes copied' })).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'I have saved them' }));
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
    expect(screen.queryByText(codes[0] as string)).not.toBeInTheDocument();
  });

  it('shows the codes without waiting for the list', async () => {
    browser();
    const list = held();
    const { user } = await open({
      '/v1/auth/factors': inTurn(() => Response.json(factors([])), list.answer),
      'POST /v1/auth/factors/passkeys': registered(codes),
    });

    await add(user);

    expect(await screen.findByRole('alertdialog')).toHaveTextContent(codes[0] as string);
  });

  it('shows the codes that arrive after the page has been left', async () => {
    browser();
    const stored = held();
    const { router, sent, user } = await open({
      '/v1/workflows': () => Response.json({ items: [] }),
      '/about.json': () => Response.json({ server: { services: [] } }),
      'POST /v1/auth/factors/passkeys': stored.answer,
    });

    await add(user);
    await waitFor(() => expect(sent('POST', '/passkeys')).toHaveLength(1));
    await act(() => router.navigate('/workflows'));
    await act(async () => stored.release(registered(codes)()));

    expect(await screen.findByRole('alertdialog')).toHaveTextContent(codes[0] as string);
    expect(router.state.location.pathname).toBe('/workflows');
  });

  it('allows one change at a time, and sends one deletion', async () => {
    browser();
    const removal = held();
    const { sent, user } = await open({ 'DELETE /v1/auth/factors/passkeys/p1': removal.answer });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));
    // Its name now says that it is deleting.
    await user.click(screen.getByRole('button', { name: /^Delete Laptop.*Deleting/ }));

    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Delete Key' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Add a passkey' })).toBeDisabled();
    await act(async () => removal.release(noContent()));
    expect(await screen.findByText('The passkey “Laptop” is deleted.')).toBeInTheDocument();
    expect(sent('DELETE', '/p1')).toHaveLength(1);
    expect(screen.getByRole('button', { name: 'Delete Key' })).toBeEnabled();
  });

  it('forgets the last message when a new passkey is being added', async () => {
    browser({ create: refuse('NotAllowedError') });
    const { user } = await open({ 'DELETE /v1/auth/factors/passkeys/p1': noContent });
    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));
    await screen.findByText('The passkey “Laptop” is deleted.');

    await add(user);

    expect(await screen.findByRole('alert')).toHaveTextContent(/cancelled/);
    expect(screen.queryByText(/is deleted/)).not.toBeInTheDocument();
  });

  it('says so when the codes cannot be copied', async () => {
    browser();
    const { user } = await open({ 'POST /v1/auth/factors/passkeys': registered(codes) });
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('refused'));

    await add(user);
    await user.click(await screen.findByRole('button', { name: 'Copy the codes' }));

    expect(screen.getByRole('alert')).toHaveTextContent(/could not be copied/);
  });

  it.each([
    ['NotAllowedError', /cancelled or took too long/],
    ['InvalidStateError', /already has a passkey/],
    ['SecurityError', /Something went wrong/],
  ])('stays on the page with a message on %s', async (name, message) => {
    browser({ create: refuse(name) });
    const { router, sent, user } = await open();

    await add(user);

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(router.state.location.pathname).toBe('/settings/security');
    expect(sent('POST', '/passkeys')).toHaveLength(0);
  });

  it('shows a refusal of the server', async () => {
    browser();
    const { user } = await open({
      'POST /v1/auth/factors/passkeys': problem(422, 'auth.passkey_rejected'),
    });

    await add(user);

    expect(await screen.findByRole('alert')).toHaveTextContent('This passkey was not accepted.');
  });

  it.each([
    ['', 'Fill in this field.'],
    ['x'.repeat(65), 'This value is too long.'],
  ])('does not send the name "%s"', async (name, message) => {
    browser();
    const { sent, user } = await open();

    if (name) await user.type(screen.getByRole('textbox', { name: /Name of the passkey/ }), name);
    await user.click(screen.getByRole('button', { name: 'Add a passkey' }));

    expect(
      screen.getByRole('textbox', { name: /Name of the passkey/ }),
    ).toHaveAccessibleDescription(expect.stringContaining(message));
    expect(sent('POST', '/options')).toHaveLength(0);
  });

  it('puts on the field a name that the server refuses', async () => {
    browser();
    const { user } = await open({
      'POST /v1/auth/factors/passkeys': problem(422, 'validation.failed', [
        { field: '/name', code: 'validation.invalid' },
      ]),
    });

    await add(user);

    await waitFor(() =>
      expect(
        screen.getByRole('textbox', { name: /Name of the passkey/ }),
      ).toHaveAccessibleDescription(/not allowed/),
    );
  });

  it('keeps the list but no form on a browser without WebAuthn', async () => {
    await open();

    expect(screen.getByText(/cannot add passkeys/)).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Add a passkey' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Delete Laptop' })).toBeInTheDocument();
  });

  it('renames a passkey', async () => {
    const { sent, user } = await open({ 'PATCH /v1/auth/factors/passkeys/p1': noContent });

    await user.click(screen.getByRole('button', { name: 'Rename Laptop' }));
    const field = within(screen.getByRole('dialog')).getByRole('textbox');
    await user.clear(field);
    await user.type(field, 'Work laptop{Enter}');

    expect(await screen.findByText(/is renamed “Work laptop”/)).toBeInTheDocument();
    expect(await sent('PATCH', '/p1')[0]?.json()).toEqual({ name: 'Work laptop' });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('keeps the dialog open when a rename is refused', async () => {
    const { user } = await open({
      'PATCH /v1/auth/factors/passkeys/p1': problem(404, 'auth.passkey_not_found'),
    });

    await user.click(screen.getByRole('button', { name: 'Rename Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Save' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/does not exist any more/);
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('deletes a passkey after a confirmation', async () => {
    const { sent, user } = await open({ 'DELETE /v1/auth/factors/passkeys/p1': noContent });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    const dialog = screen.getByRole('alertdialog', { name: 'Delete Laptop?' });
    expect(dialog).not.toHaveTextContent('last second step');
    expect(sent('DELETE', '/p1')).toHaveLength(0);
    await user.click(within(dialog).getByRole('button', { name: 'Delete the passkey' }));

    expect(await screen.findByText('The passkey “Laptop” is deleted.')).toBeInTheDocument();
    expect(sent('DELETE', '/p1')).toHaveLength(1);
  });

  it('warns before the last second step goes, and can be left', async () => {
    const { sent, user } = await open({
      '/v1/auth/factors': () => Response.json(factors([laptop])),
    });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));

    expect(screen.getByRole('alertdialog')).toHaveTextContent('your last second step');
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument();
    expect(sent('DELETE', '/p1')).toHaveLength(0);
  });

  it('says why a passkey could not be deleted', async () => {
    const { user } = await open({
      'DELETE /v1/auth/factors/passkeys/p1': problem(403, 'auth.factor_required'),
    });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/authenticator application first/);
  });

  it('can be read in French', async () => {
    browser();
    await open();

    await act(() => i18n.changeLanguage('fr'));

    expect(screen.getByRole('heading', { level: 1, name: 'Sécurité' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Ajouter une passkey' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Supprimer Laptop' })).toBeInTheDocument();
  });
});

describe('re-authentication', () => {
  const password = () => screen.getByLabelText(/^Password/);

  it('asks for the password, then does the action again', async () => {
    browser();
    const { sent, user } = await open({
      'POST /v1/auth/factors/passkeys/options': inTurn(stale, options),
      'POST /v1/auth/reauthenticate': inTurn(problem(401, 'auth.invalid_credentials'), confirmed),
    });

    await add(user);
    await screen.findByRole('dialog', { name: 'Confirm it is you' });
    await waitFor(() => expect(password()).toHaveFocus());
    await user.keyboard('{Enter}');
    expect(password()).toHaveAccessibleDescription(/Fill in this field/);
    await user.keyboard('wrong{Enter}');
    await waitFor(() => expect(password()).toHaveAccessibleDescription(/This password is wrong/));

    await user.click(screen.getByRole('button', { name: 'Confirm' }));

    expect(await screen.findByText('The passkey “Phone” is added.')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(sent('POST', '/options')).toHaveLength(2);
    expect(await sent('POST', '/reauthenticate')[1]?.json()).toEqual({ password: 'wrong' });
  });

  it('accepts a passkey', async () => {
    browser();
    const { sent, user } = await open({
      'DELETE /v1/auth/factors/passkeys/p1': inTurn(stale, noContent),
      'POST /v1/auth/reauthenticate/passkey-options': options,
      'POST /v1/auth/reauthenticate': confirmed,
    });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));
    await user.click(await screen.findByRole('button', { name: 'Use my passkey' }));

    expect(await screen.findByText('The passkey “Laptop” is deleted.')).toBeInTheDocument();
    expect(await sent('POST', '/reauthenticate')[0]?.json()).toEqual({
      method: 'passkey',
      credential: { id: 'abc' },
    });
    expect(sent('DELETE', '/p1')).toHaveLength(2);
  });

  it.each([
    ['a cancelled prompt', refuse('NotAllowedError'), confirmed, /cancelled/],
    ['a refused passkey', credential, problem(401, 'auth.invalid_second_step'), /was not accepted/],
    ['too many attempts', credential, problem(429, 'auth.rate_limited'), /Too many attempts/],
  ])('explains %s and stays open', async (_, get, answer, message) => {
    browser({ get });
    const { user } = await open({
      'DELETE /v1/auth/factors/passkeys/p1': stale,
      'POST /v1/auth/reauthenticate/passkey-options': options,
      'POST /v1/auth/reauthenticate': answer,
    });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));
    await user.click(await screen.findByRole('button', { name: 'Use my passkey' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('offers the password only to an account without passkey', async () => {
    browser();
    const { user } = await open({
      '/v1/auth/factors': () => Response.json(factors([], true)),
      'POST /v1/auth/factors/passkeys/options': stale,
    });

    await add(user);

    await screen.findByRole('dialog', { name: 'Confirm it is you' });
    expect(screen.queryByRole('button', { name: 'Use my passkey' })).not.toBeInTheDocument();
  });

  it('offers the password only on a browser without WebAuthn', async () => {
    const { user } = await open({ 'DELETE /v1/auth/factors/passkeys/p1': stale });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));

    await screen.findByRole('dialog', { name: 'Confirm it is you' });
    expect(screen.queryByRole('button', { name: 'Use my passkey' })).not.toBeInTheDocument();
  });

  it('changes nothing and says nothing when the dialog is closed', async () => {
    browser();
    const { sent, user } = await open({ 'DELETE /v1/auth/factors/passkeys/p1': stale });

    await user.click(screen.getByRole('button', { name: 'Delete Laptop' }));
    await user.click(screen.getByRole('button', { name: 'Delete the passkey' }));
    await screen.findByRole('dialog');
    await user.keyboard('{Escape}');

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(sent('DELETE', '/p1')).toHaveLength(1);
  });
});

import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { Passkey } from 'react-native-passkey';

import { createAreaApi } from '@/api/client';
import { useSession } from '@/features/auth/SessionProvider';
import { fakeServer, fakeSession } from '@/features/workflows/testing';
import { i18n } from '@/i18n';

import { PendingRecoveryCodes } from './PendingRecoveryCodes';
import { SecurityScreen } from './SecurityScreen';

let mockAddress = 'https://area.example';
const mockRouter = { canGoBack: () => true, back: jest.fn() };
jest.mock('expo-router', () => ({ useRouter: () => mockRouter }));
jest.mock('@/features/auth/SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: mockAddress }),
}));
jest.mock('react-native-passkey', () => ({
  Passkey: { isSupported: jest.fn(), create: jest.fn(), get: jest.fn(), cancel: jest.fn() },
}));

const key = {
  id: 'k1',
  name: 'My phone',
  createdAt: '2026-12-01T10:00:00Z',
  synced: true,
};
const factors = (passkeys: object[]) => ({
  totp: { enabled: false },
  recoveryCodesRemaining: passkeys.length ? 10 : 0,
  passkeys,
});
const creation = { publicKey: { rp: { id: 'area.example' }, challenge: 'abc' } };
const testQueryClient = () =>
  new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: Number.POSITIVE_INFINITY },
      mutations: { gcTime: Number.POSITIVE_INFINITY },
    },
  });
const withClient = (client: QueryClient, children: ReactNode) => (
  <QueryClientProvider client={client}>{children}</QueryClientProvider>
);
/** An answer the test gives when it wants to. */
function held() {
  let give: (response: Response) => void = () => {};
  const response = new Promise<Response>((resolve) => {
    give = resolve;
  });
  return { route: () => response, give };
}
const reauthentication = () =>
  Response.json({ code: 'auth.reauthentication_required' }, { status: 403 });

/** The screen under the recovery codes, as in the root layout; `isLeft` is another screen. */
function App({ isLeft = false }: { isLeft?: boolean }) {
  return (
    <>
      {isLeft ? null : <SecurityScreen />}
      <PendingRecoveryCodes />
    </>
  );
}

/** Call after `fakeServer`: openapi-fetch keeps the fetch it finds when the client is created. */
async function show() {
  const session = { ...fakeSession(), api: createAreaApi(mockAddress, () => 'token') };
  jest.mocked(useSession).mockReturnValue(session);
  const client = testQueryClient();
  const view = await render(withClient(client, <App />));
  return {
    session,
    rerender: (isLeft = false) => view.rerender(withClient(client, <App isLeft={isLeft} />)),
  };
}

async function addKey(name: string) {
  await fireEvent.changeText(await screen.findByLabelText('Name of the passkey'), name);
  await fireEvent.press(screen.getByRole('button', { name: 'Add a passkey' }));
}

describe('SecurityScreen', () => {
  beforeEach(async () => {
    mockAddress = 'https://area.example';
    jest.mocked(Passkey.isSupported).mockReset().mockReturnValue(true);
    jest
      .mocked(Passkey.create)
      .mockReset()
      .mockResolvedValue({ id: 'new' } as never);
    jest
      .mocked(Passkey.get)
      .mockReset()
      .mockResolvedValue({ id: 'used' } as never);
    await i18n.changeLanguage('en');
  });

  it('lists the passkeys with their dates, in French too', async () => {
    await i18n.changeLanguage('fr');
    fakeServer({ 'GET /api/v1/auth/factors': () => Response.json(factors([key])) });
    await show();

    expect(await screen.findByText('My phone')).toBeOnTheScreen();
    expect(screen.getByText('Jamais utilisée')).toBeOnTheScreen();
    expect(screen.getByText('Synchronisée entre vos appareils')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Supprimer My phone' })).toBeOnTheScreen();
  });

  it('goes back to the profile', async () => {
    fakeServer({ 'GET /api/v1/auth/factors': () => Response.json(factors([])) });
    await show();

    await fireEvent.press(screen.getByRole('button', { name: 'Back' }));

    expect(mockRouter.back).toHaveBeenCalledTimes(1);
  });

  it('adds a passkey and shows the recovery codes once', async () => {
    const sent: unknown[] = [];
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': () => Response.json(creation),
      'POST /api/v1/auth/factors/passkeys': async (request) => {
        sent.push(await request.json());
        return Response.json(
          { passkey: key, recoveryCodes: ['AAAA-BBBB', 'CCCC-DDDD'] },
          { status: 201 },
        );
      },
    });
    await show();

    await addKey('  My phone ');

    expect(await screen.findByText('AAAA-BBBB')).toBeOnTheScreen();
    expect(sent).toEqual([{ name: 'My phone', credential: { id: 'new' } }]);
    await fireEvent.press(screen.getByRole('button', { name: 'I have saved them' }));
    await waitFor(() => expect(screen.queryByText('AAAA-BBBB')).toBeNull());
  });

  it.each([
    ['the password', 'password'],
    ['a passkey', 'passkey'],
  ])('asks to prove who the user is again, with %s, then adds', async (_case, method) => {
    let proved: unknown;
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([key])),
      'POST /api/v1/auth/factors/passkeys/options': () =>
        proved ? Response.json(creation) : reauthentication(),
      'POST /api/v1/auth/reauthenticate/passkey-options': () =>
        Response.json({ publicKey: { rpId: 'area.example', challenge: 'def' } }),
      'POST /api/v1/auth/reauthenticate': async (request) => {
        proved = await request.json();
        return new Response(null, { status: 204 });
      },
      'POST /api/v1/auth/factors/passkeys': () =>
        Response.json({ passkey: { ...key, name: 'Tablet' } }, { status: 201 }),
    });
    await show();
    await addKey('Tablet');

    await screen.findByText('Confirm it is you');
    if (method === 'password') {
      await fireEvent.changeText(screen.getByLabelText('Password'), 'correct horse');
      await fireEvent.press(screen.getByRole('button', { name: 'Confirm' }));
    } else {
      await fireEvent.press(screen.getByRole('button', { name: 'Use my passkey' }));
    }

    expect(await screen.findByText('The passkey “Tablet” is added.')).toBeOnTheScreen();
    expect(proved).toEqual(
      method === 'password'
        ? { password: 'correct horse' }
        : { method: 'passkey', credential: { id: 'used' } },
    );
  });

  it('adds nothing when the re-authentication is cancelled', async () => {
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': reauthentication,
    });
    await show();
    await addKey('Tablet');

    await fireEvent.press(await screen.findByRole('button', { name: 'Cancel' }));

    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Add a passkey' })).toBeEnabled(),
    );
    expect(screen.queryByRole('alert')).toBeNull();
    expect(Passkey.create).not.toHaveBeenCalled();
  });

  it('says why the phone did not make the passkey', async () => {
    jest.mocked(Passkey.create).mockRejectedValue({ error: 'CredentialAlreadyExists' });
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': () => Response.json(creation),
    });
    await show();

    await addKey('Tablet');

    expect(await screen.findByRole('alert')).toHaveTextContent(/already has a passkey/);
  });

  it('asks for a name before anything', async () => {
    const fetch = fakeServer({ 'GET /api/v1/auth/factors': () => Response.json(factors([])) });
    await show();

    await addKey('   ');

    expect(screen.getByText(/Fill in this field/)).toBeOnTheScreen();
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it('renames a passkey', async () => {
    let sent: unknown;
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([key])),
      'PATCH /api/v1/auth/factors/passkeys/k1': async (request) => {
        sent = await request.json();
        return Response.json({ ...key, name: 'Old phone' });
      },
    });
    await show();

    await fireEvent.press(await screen.findByRole('button', { name: 'Rename My phone' }));
    await fireEvent.changeText(screen.getByDisplayValue('My phone'), 'Old phone');
    await fireEvent.press(screen.getByRole('button', { name: 'Save' }));

    expect(await screen.findByText(/renamed “Old phone”/)).toBeOnTheScreen();
    expect(sent).toEqual({ name: 'Old phone' });
  });

  it('warns about the last second step, then deletes', async () => {
    const fetch = fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([key])),
      'DELETE /api/v1/auth/factors/passkeys/k1': () => new Response(null, { status: 204 }),
    });
    await show();

    await fireEvent.press(await screen.findByRole('button', { name: 'Delete My phone' }));
    expect(screen.getByRole('alert')).toHaveTextContent(/last second step/);
    await fireEvent.press(screen.getByRole('button', { name: 'Delete the passkey' }));

    expect(await screen.findByText(/“My phone” is deleted/)).toBeOnTheScreen();
    expect(fetch.mock.calls.map(([request]) => (request as Request).method)).toContain('DELETE');
  });

  it.each([
    ['a phone without passkeys', false, 'https://area.example', /This phone cannot use passkeys/],
    ['a server without https', true, 'http://10.0.2.2:8080', /need a server reached with https/],
  ])('keeps the list but adds nothing on %s', async (_case, isSupported, address, message) => {
    jest.mocked(Passkey.isSupported).mockReturnValue(isSupported);
    mockAddress = address;
    fakeServer({ 'GET /api/v1/auth/factors': () => Response.json(factors([key])) });
    await show();

    expect(await screen.findByText(message)).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Delete My phone' })).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Add a passkey' })).toBeNull();
  });

  it('says that a server without the routes does not offer passkeys', async () => {
    fakeServer({});
    await show();

    expect(await screen.findByRole('alert')).toHaveTextContent(/does not offer passkeys/);
  });

  it('keeps the recovery codes when the screen is left before the answer', async () => {
    const registration = held();
    const fetch = fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': () => Response.json(creation),
      'POST /api/v1/auth/factors/passkeys': registration.route,
    });
    const app = await show();
    await addKey('Tablet');
    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(3));

    await app.rerender(true);
    await act(async () =>
      registration.give(
        Response.json({ passkey: key, recoveryCodes: ['AAAA-BBBB'] }, { status: 201 }),
      ),
    );

    expect(await screen.findByText('AAAA-BBBB')).toBeOnTheScreen();
  });

  it('does not show the codes of a session to the next one', async () => {
    fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': () => Response.json(creation),
      'POST /api/v1/auth/factors/passkeys': () =>
        Response.json({ passkey: key, recoveryCodes: ['AAAA-BBBB'] }, { status: 201 }),
    });
    const app = await show();
    await addKey('Tablet');
    await screen.findByText('AAAA-BBBB');

    jest.mocked(useSession).mockReturnValue({ ...app.session, sessionKey: {} });
    await app.rerender();

    expect(screen.queryByText('AAAA-BBBB')).toBeNull();
  });

  it('starts no second sensitive action while one runs', async () => {
    const removal = held();
    const fetch = fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([key])),
      'DELETE /api/v1/auth/factors/passkeys/k1': removal.route,
    });
    await show();
    await fireEvent.press(await screen.findByRole('button', { name: 'Delete My phone' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Delete the passkey' }));

    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Delete My phone' })).toBeDisabled(),
    );
    expect(screen.getByRole('button', { name: 'Add a passkey' })).toBeDisabled();
    await fireEvent.press(screen.getByRole('button', { name: 'Delete My phone' }));
    expect(screen.queryByRole('button', { name: 'Delete the passkey' })).toBeNull();

    await act(async () => removal.give(new Response(null, { status: 204 })));
    const deletions = fetch.mock.calls.filter(([r]) => (r as Request).method === 'DELETE');
    expect(deletions).toHaveLength(1);
  });

  it('drops the action when the screen is left during the re-authentication', async () => {
    const fetch = fakeServer({
      'GET /api/v1/auth/factors': () => Response.json(factors([])),
      'POST /api/v1/auth/factors/passkeys/options': reauthentication,
    });
    const app = await show();
    await addKey('Tablet');
    await screen.findByText('Confirm it is you');

    await app.rerender(true);

    expect(screen.queryByText('Confirm it is you')).toBeNull();
    expect(fetch).toHaveBeenCalledTimes(2);
    expect(Passkey.create).not.toHaveBeenCalled();
  });
});

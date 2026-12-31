import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';

import { ServerAddressProvider } from '@/features/server/ServerAddressProvider';
import { loadServerAddress } from '@/features/server/serverAddressStore';

import { SessionProvider, type SessionState, useSession } from './SessionProvider';
import { clearSessionToken, loadSessionToken, saveSessionToken } from './sessionStore';

jest.mock('@/features/server/serverAddressStore', () => ({
  loadServerAddress: jest.fn(async () => 'http://10.0.2.2:8080'),
  saveServerAddress: jest.fn(async () => {}),
}));
jest.mock('./sessionStore', () => ({
  loadSessionToken: jest.fn(),
  saveSessionToken: jest.fn(async () => {}),
  clearSessionToken: jest.fn(async () => {}),
}));

const realFetch = globalThis.fetch;
let session: SessionState | undefined;

function Probe() {
  session = useSession();
  if (!session.ready) return <Text>loading</Text>;
  return <Text>{session.signedIn ? 'signed in' : `signed out ${session.endedBecause ?? ''}`}</Text>;
}

async function renderSession() {
  const client = new QueryClient({
    defaultOptions: { queries: { gcTime: Number.POSITIVE_INFINITY } },
  });
  await render(
    <QueryClientProvider client={client}>
      <ServerAddressProvider>
        <SessionProvider>
          <Probe />
        </SessionProvider>
      </ServerAddressProvider>
    </QueryClientProvider>,
  );
  return client;
}

describe('SessionProvider', () => {
  beforeEach(() => {
    globalThis.fetch = realFetch;
    jest.mocked(saveSessionToken).mockClear();
    jest.mocked(clearSessionToken).mockClear();
    jest.mocked(loadServerAddress).mockResolvedValue('http://10.0.2.2:8080');
  });

  it('forgets what was read for an account when its session ends', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue('saved-token');
    const client = await renderSession();
    await screen.findByText('signed in');
    client.setQueryData(['workflows'], ['of the first account']);

    await act(async () => session?.signOut());

    expect(client.getQueryData(['workflows'])).toBeUndefined();
  });

  it('keeps what is read before a login', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue(null);
    const client = await renderSession();
    await screen.findByText(/signed out/);
    client.setQueryData(['server'], 'known');

    await act(async () => session?.signIn('new-token'));

    expect(client.getQueryData(['server'])).toBe('known');
  });

  it('stays signed in with the token saved on the phone, and sends it as a bearer token', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue('saved-token');
    const fetch = jest.fn(async (_input: RequestInfo | URL) => Response.json({ email: 'a@b.c' }));
    globalThis.fetch = fetch as typeof globalThis.fetch;
    await renderSession();
    await screen.findByText('signed in');

    await session?.api?.GET('/v1/auth/me');

    const request = fetch.mock.calls[0]?.[0];
    if (!(request instanceof Request)) throw new Error('no request');
    expect(request.headers.get('Authorization')).toBe('Bearer saved-token');
  });

  it('saves the token at login and deletes it at logout', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue(null);
    await renderSession();
    await screen.findByText(/signed out/);

    await act(() => session?.signIn('new-token') ?? Promise.resolve());
    expect(saveSessionToken).toHaveBeenCalledWith('new-token');
    expect(screen.getByText('signed in')).toBeTruthy();

    await act(() => session?.signOut() ?? Promise.resolve());
    expect(clearSessionToken).toHaveBeenCalled();
    expect(screen.getByText(/signed out/)).toBeTruthy();
  });

  it('ends the session when the server answers 401 to the token', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue('expired-token');
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json(
        { type: 'about:blank', title: 'Unauthorized', status: 401, code: 'auth.unauthenticated' },
        { status: 401 },
      ),
    ) as typeof globalThis.fetch;
    await renderSession();
    await screen.findByText('signed in');

    await act(async () => {
      await session?.api?.GET('/v1/auth/me');
    });

    expect(await screen.findByText('signed out auth.unauthenticated')).toBeTruthy();
    expect(clearSessionToken).toHaveBeenCalled();
  });

  it('keeps the session when a second-step code is wrong', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue('saved-token');
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json(
        {
          type: 'about:blank',
          title: 'Unauthorized',
          status: 401,
          code: 'auth.invalid_second_step',
        },
        { status: 401 },
      ),
    ) as typeof globalThis.fetch;
    await renderSession();
    await screen.findByText('signed in');

    await act(async () => {
      await session?.api?.POST('/v1/auth/factors/totp/confirm', { body: { code: '000000' } });
    });

    expect(screen.getByText('signed in')).toBeTruthy();
    expect(clearSessionToken).not.toHaveBeenCalled();
  });

  it('keeps the session when a password asked again is wrong', async () => {
    jest.mocked(loadSessionToken).mockResolvedValue('saved-token');
    globalThis.fetch = jest.fn(async (_input: RequestInfo | URL) =>
      Response.json(
        {
          type: 'about:blank',
          title: 'Unauthorized',
          status: 401,
          code: 'auth.invalid_credentials',
        },
        { status: 401 },
      ),
    ) as typeof globalThis.fetch;
    await renderSession();
    await screen.findByText('signed in');

    await act(async () => {
      await session?.api?.POST('/v1/auth/reauthenticate', { body: { password: 'wrong' } });
    });

    expect(screen.getByText('signed in')).toBeTruthy();
    expect(clearSessionToken).not.toHaveBeenCalled();
  });
});

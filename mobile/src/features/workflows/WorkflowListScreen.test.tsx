import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';

import { Linking } from 'react-native';

import { ApiError } from '@/api/ApiError';
import { useSession } from '@/features/auth/SessionProvider';
import { i18n } from '@/i18n';

import { catalogue, fakeServer, fakeSession, withQueryClient, workflow } from './testing';
import { WorkflowListScreen } from './WorkflowListScreen';
import { retryApiCall } from './workflowsApi';

const mockRouter = { push: jest.fn() };
jest.mock('expo-router', () => ({ useRouter: () => mockRouter }));
jest.mock('@/features/auth/SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'http://10.0.2.2:8080', ready: true, setAddress: jest.fn() }),
}));

const problem = (status: number, code: string) =>
  Response.json(
    { type: 'about:blank', title: 'Error', status, code },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );

async function renderList() {
  jest.mocked(useSession).mockReturnValue(fakeSession());
  await render(withQueryClient(<WorkflowListScreen />));
}

describe('WorkflowListScreen', () => {
  beforeEach(async () => {
    mockRouter.push.mockClear();
    await i18n.changeLanguage('en');
  });

  it('lists each workflow with its state written out', async () => {
    fakeServer({
      'GET /api/v1/workflows': () =>
        Response.json({
          items: [workflow('w1', 'Issues to Discord', true), workflow('w2', 'Playlist', false)],
        }),
    });
    await renderList();

    expect(await screen.findByText('Issues to Discord')).toBeTruthy();
    expect(screen.getByText('Active')).toBeTruthy();
    expect(screen.getByText('Paused')).toBeTruthy();
    expect(screen.getByLabelText('Turn on Playlist')).toBeTruthy();
  });

  it('sends the new state to the server when a switch is toggled', async () => {
    const server = fakeServer({
      'GET /api/v1/workflows': () => Response.json({ items: [workflow('w2', 'Playlist', false)] }),
      'PATCH /api/v1/workflows/w2': () => Response.json(workflow('w2', 'Playlist', true)),
    });
    await renderList();

    await fireEvent.press(await screen.findByRole('switch', { name: 'Turn on Playlist' }));

    expect(await screen.findByText('Active')).toBeTruthy();
    const patch = server.mock.calls
      .map(([request]) => request as Request)
      .find((r) => r.method === 'PATCH');
    await expect(patch?.json()).resolves.toEqual({ enabled: true });
  });

  it('puts the switch back and says why when the server refuses', async () => {
    fakeServer({
      'GET /api/v1/workflows': () => Response.json({ items: [workflow('w2', 'Playlist', false)] }),
      'PATCH /api/v1/workflows/w2': () => problem(503, 'server.unavailable'),
    });
    await renderList();

    await fireEvent.press(await screen.findByRole('switch', { name: 'Turn on Playlist' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/Playlist could not be changed/);
    await waitFor(() => expect(screen.getByText('Paused')).toBeTruthy());
  });

  it('points to the web app when there is no workflow yet', async () => {
    fakeServer({ 'GET /api/v1/workflows': () => Response.json({ items: [] }) });
    await renderList();

    expect(await screen.findByText(/created on the web/)).toBeTruthy();
  });

  it('puts first the AREA whose service must be connected again', async () => {
    const other = workflow('w1', 'Playlist', true);
    other.graph = { nodes: other.graph.nodes.slice(0, 1), edges: [] };
    fakeServer({
      'GET /api/v1/workflows': () =>
        Response.json({ items: [other, workflow('w2', 'Issues to Discord', true)] }),
      'GET /api/about.json': () => Response.json(catalogue),
      'GET /api/v1/connections': () =>
        Response.json({
          items: [
            { id: 'c1', serviceId: 'discord', status: 'needs_reauth' },
            { id: 'c2', serviceId: 'github', status: 'connected' },
          ],
        }),
    });
    const open = jest.spyOn(Linking, 'openURL').mockResolvedValue();
    await renderList();

    expect(await screen.findByRole('header', { name: '1 AREA needs you' })).toBeOnTheScreen();
    expect(screen.getAllByRole('link').map((link) => link.props.accessibilityLabel)).toEqual([
      'Issues to Discord',
      'Playlist',
      undefined,
    ]);
    await fireEvent.press(await screen.findByRole('button', { name: 'Reconnect Discord' }));
    expect(open).toHaveBeenCalledWith('http://10.0.2.2:8080/services');
  });

  it.each([
    ['All good', ['github', 'discord'], undefined],
    ['1 AREA needs you', ['github'], undefined],
    ['My AREAs', ['github', 'discord'], 'more'],
    ['My AREAs', undefined, undefined],
  ])('says "%s" when %p are connected and the next page is %p', async (title, connected, next) => {
    fakeServer({
      'GET /api/v1/workflows': () =>
        Response.json({ items: [workflow('w1', 'Playlist', true)], nextCursor: next }),
      'GET /api/about.json': () => Response.json(catalogue),
      'GET /api/v1/connections': () =>
        connected
          ? Response.json({
              items: connected.map((serviceId) => ({
                id: serviceId,
                serviceId,
                status: 'connected',
              })),
            })
          : problem(503, 'server.unavailable'),
    });
    await renderList();
    expect(await screen.findByRole('header', { name: title })).toBeOnTheScreen();
  });

  it('keeps the list when the server stops answering, without its switches', async () => {
    let isDown = false;
    fakeServer({
      'GET /api/v1/workflows': () =>
        isDown
          ? problem(503, 'server.unavailable')
          : Response.json({ items: [workflow('w1', 'Playlist', true)] }),
    });
    await renderList();
    await screen.findByText('Playlist');

    isDown = true;
    await act(async () => screen.getByTestId('screen').props.refreshControl.props.onRefresh());
    expect(await screen.findByRole('button', { name: 'Try again' })).toBeOnTheScreen();
    expect(screen.getByText('Playlist')).toBeOnTheScreen();
    expect(screen.getByRole('switch', { name: 'Turn on Playlist' })).toBeDisabled();
  });

  it('opens the history of a workflow', async () => {
    fakeServer({
      'GET /api/v1/workflows': () =>
        Response.json({ items: [workflow('w1', 'Issues to Discord', true)] }),
    });
    await renderList();

    await fireEvent.press(await screen.findByRole('link', { name: 'Issues to Discord' }));

    expect(mockRouter.push).toHaveBeenCalledWith({
      pathname: '/workflows/[id]',
      params: { id: 'w1' },
    });
  });
});

describe('retryApiCall', () => {
  it('retries only when the server was unavailable, twice at most', () => {
    expect(retryApiCall(0, new TypeError('Network request failed'))).toBe(true);
    expect(retryApiCall(1, new ApiError('server.unavailable'))).toBe(true);
    expect(retryApiCall(2, new ApiError('server.unavailable'))).toBe(false);
    expect(retryApiCall(0, new ApiError('server.not_implemented'))).toBe(false);
  });
});

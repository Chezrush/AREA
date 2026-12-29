import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { ApiError } from '@/api/ApiError';
import { useSession } from '@/features/auth/SessionProvider';
import { i18n } from '@/i18n';
import { fakeServer, fakeSession, withQueryClient, workflow } from './testing';
import { WorkflowListScreen } from './WorkflowListScreen';
import { retryApiCall } from './workflowsApi';

const mockRouter = { push: jest.fn() };
jest.mock('expo-router', () => ({ Stack: { Screen: () => null }, useRouter: () => mockRouter }));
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
    expect(screen.getByText('Enabled')).toBeTruthy();
    expect(screen.getByText('Disabled')).toBeTruthy();
    expect(screen.getByLabelText('Enable Playlist')).toBeTruthy();
  });

  it('sends the new state to the server when a switch is toggled', async () => {
    const server = fakeServer({
      'GET /api/v1/workflows': () => Response.json({ items: [workflow('w2', 'Playlist', false)] }),
      'PATCH /api/v1/workflows/w2': () => Response.json(workflow('w2', 'Playlist', true)),
    });
    await renderList();

    await fireEvent(await screen.findByLabelText('Enable Playlist'), 'valueChange', true);

    expect(await screen.findByText('Enabled')).toBeTruthy();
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

    await fireEvent(await screen.findByLabelText('Enable Playlist'), 'valueChange', true);

    expect(await screen.findByRole('alert')).toHaveTextContent(/Playlist could not be changed/);
    await waitFor(() => expect(screen.getByText('Disabled')).toBeTruthy());
  });

  it('points to the web app when there is no workflow yet', async () => {
    fakeServer({ 'GET /api/v1/workflows': () => Response.json({ items: [] }) });
    await renderList();

    expect(await screen.findByText(/Create them in the web app/)).toBeTruthy();
  });

  it('opens the history of a workflow', async () => {
    fakeServer({
      'GET /api/v1/workflows': () =>
        Response.json({ items: [workflow('w1', 'Issues to Discord', true)] }),
    });
    await renderList();

    await fireEvent.press(await screen.findByLabelText('Issues to Discord, Enabled'));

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

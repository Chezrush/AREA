import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, within } from '@testing-library/react-native';

import { useSession } from '@/features/auth/SessionProvider';
import { i18n } from '@/i18n';
import { nodeName } from './runsApi';
import {
  catalogue,
  type FakeRoutes,
  fakeServer,
  fakeSession,
  withQueryClient,
  workflow,
} from './testing';
import { WorkflowScreen } from './WorkflowScreen';

const mockRouter = { canGoBack: jest.fn(() => true), back: jest.fn(), replace: jest.fn() };
jest.mock('expo-router', () => ({
  useRouter: () => mockRouter,
  Stack: { Screen: () => null },
}));
jest.mock('@/features/auth/SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'http://10.0.2.2:8080', ready: true, setAddress: jest.fn() }),
}));

function serve(runs: unknown[], routes: FakeRoutes = {}) {
  fakeServer({
    'GET /api/v1/workflows/w1': () => Response.json(workflow('w1', 'Issues to Discord', true)),
    'GET /api/v1/workflows/w1/runs': () => Response.json({ items: runs }),
    'GET /api/about.json': () => Response.json(catalogue),
    ...routes,
  });
  jest.mocked(useSession).mockReturnValue(fakeSession());
}

describe('WorkflowScreen', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en');
  });

  it('shows each run with its status and the node that failed, by name', async () => {
    serve([
      {
        id: 'r2',
        workflowId: 'w1',
        workflowVersion: 1,
        status: 'failed',
        failedNodeId: 'node_2',
        createdAt: '2026-12-14T09:00:00Z',
      },
      {
        id: 'r1',
        workflowId: 'w1',
        workflowVersion: 1,
        status: 'succeeded',
        createdAt: '2026-12-13T09:00:00Z',
      },
    ]);
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));

    expect(await screen.findByText('Failed at: Send a message (node_2)')).toBeTruthy();
    expect(screen.getByText('Failed')).toBeTruthy();
    expect(screen.getByText('Succeeded')).toBeTruthy();
  });

  it('says when the workflow has not run yet', async () => {
    serve([]);
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));

    expect(await screen.findByText('This AREA has not run yet.')).toBeTruthy();
  });

  it('lists the steps with what they do and their service', async () => {
    serve([]);
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));

    const steps = within(await screen.findByLabelText('The chain'));
    expect(await steps.findByText('New issue')).toBeOnTheScreen();
    expect(steps.getByText('Send a message')).toBeOnTheScreen();
    expect(screen.getByRole('header', { name: 'Issues to Discord' })).toBeOnTheScreen();
  });

  it('pauses the AREA here and in the list', async () => {
    serve([], {
      'PATCH /api/v1/workflows/w1': () => Response.json(workflow('w1', 'Issues to Discord', false)),
    });
    const client = new QueryClient({
      defaultOptions: {
        queries: { retry: false, gcTime: Number.POSITIVE_INFINITY },
        mutations: { gcTime: Number.POSITIVE_INFINITY },
      },
    });
    const list = ['workflows', 'http://10.0.2.2:8080'];
    client.setQueryData(list, {
      pages: [{ items: [workflow('w1', 'Issues to Discord', true)] }],
      pageParams: [undefined],
    });
    await render(
      <QueryClientProvider client={client}>
        <WorkflowScreen workflowId="w1" />
      </QueryClientProvider>,
    );

    await fireEvent.press(await screen.findByRole('switch', { name: 'Turn on Issues to Discord' }));

    expect(await screen.findByText('Paused')).toBeOnTheScreen();
    expect(client.getQueryData(list)).toMatchObject({ pages: [{ items: [{ enabled: false }] }] });
  });

  it('says why the AREA could not be paused when the server refuses', async () => {
    serve([]);
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));

    // The fake server has no route to change a workflow: it answers 404.
    await fireEvent.press(await screen.findByRole('switch', { name: 'Turn on Issues to Discord' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /Issues to Discord could not be changed/,
    );
    expect(screen.getByText('Active')).toBeOnTheScreen();
  });

  it('says which service to connect', async () => {
    serve([], {
      'GET /api/v1/connections': () =>
        Response.json({ items: [{ id: 'c1', serviceId: 'github', status: 'connected' }] }),
    });
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));
    expect(await screen.findByRole('button', { name: 'Reconnect Discord' })).toBeOnTheScreen();
    expect(screen.getByText('Reconnect')).toBeOnTheScreen();
  });

  it('goes back to the list', async () => {
    serve([]);
    await render(withQueryClient(<WorkflowScreen workflowId="w1" />));
    await screen.findByRole('header', { name: 'Issues to Discord' });
    await fireEvent.press(screen.getByRole('button', { name: 'Back to My AREAs' }));
    expect(mockRouter.back).toHaveBeenCalled();
  });
});

describe('nodeName', () => {
  const graph = workflow('w1', 'x', true).graph;

  it('names the node from the catalogue in the current language', () => {
    expect(nodeName('node_2', graph, catalogue, 'fr')).toBe('Envoyer un message (node_2)');
  });

  it('falls back to the node id when the catalogue does not know it', () => {
    expect(nodeName('trigger', graph, { ...catalogue, services: [] }, 'en')).toBe('trigger');
    expect(nodeName('node_9', undefined, undefined, 'en')).toBe('node_9');
  });
});

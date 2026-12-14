import type { Schema } from '@area/api-client';
import { beforeEach, describe, expect, it, jest } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';

import { useSession } from '@/features/auth/SessionProvider';
import { i18n } from '@/i18n';

import { RunHistoryScreen } from './RunHistoryScreen';
import { nodeName } from './runsApi';
import { fakeServer, fakeSession, withQueryClient, workflow } from './testing';

jest.mock('expo-router', () => ({ Stack: { Screen: () => null } }));
jest.mock('@/features/auth/SessionProvider', () => ({ useSession: jest.fn() }));
jest.mock('@/features/server/ServerAddressProvider', () => ({
  useServerAddress: () => ({ address: 'http://10.0.2.2:8080', ready: true, setAddress: jest.fn() }),
}));

const catalogue: Schema<'About'> = {
  schema_version: 1,
  catalog_version: 'v1',
  services: [
    {
      id: 'discord',
      name: { en: 'Discord', fr: 'Discord' },
      auth: { type: 'oauth2' },
      actions: [],
      reactions: [
        {
          id: 'send_message',
          description: { en: 'Send a message', fr: 'Envoyer un message' },
          params: { type: 'object', properties: {} },
          outputs: {},
        },
      ],
    },
  ],
};

function serve(runs: unknown[]) {
  fakeServer({
    'GET /api/v1/workflows/w1': () => Response.json(workflow('w1', 'Issues to Discord', true)),
    'GET /api/v1/workflows/w1/runs': () => Response.json({ items: runs }),
    'GET /api/about.json': () => Response.json(catalogue),
  });
  jest.mocked(useSession).mockReturnValue(fakeSession());
}

describe('RunHistoryScreen', () => {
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
    await render(withQueryClient(<RunHistoryScreen workflowId="w1" />));

    expect(await screen.findByText('Failed at: Send a message (node_2)')).toBeTruthy();
    expect(screen.getByText('⚠ Failed')).toBeTruthy();
    expect(screen.getByText('Succeeded')).toBeTruthy();
  });

  it('says when the workflow has not run yet', async () => {
    serve([]);
    await render(withQueryClient(<RunHistoryScreen workflowId="w1" />));

    expect(await screen.findByText('This workflow has not run yet.')).toBeTruthy();
  });
});

describe('nodeName', () => {
  const graph = workflow('w1', 'x', true).graph;

  it('names the node from the catalogue in the current language', () => {
    expect(nodeName('node_2', graph, catalogue, 'fr')).toBe('Envoyer un message (node_2)');
  });

  it('falls back to the node id when the catalogue does not know it', () => {
    expect(nodeName('trigger', graph, catalogue, 'en')).toBe('trigger');
    expect(nodeName('node_9', undefined, undefined, 'en')).toBe('node_9');
  });
});

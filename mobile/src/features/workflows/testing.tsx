import type { Schema } from '@area/api-client';
import { jest } from '@jest/globals';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';

import { createAreaApi } from '@/api/client';

/** Routes of a fake server: path + method → response. Anything else is a 404. */
export type FakeRoutes = Record<string, (request: Request) => Response | Promise<Response>>;

/** Replaces fetch with the fake routes; returns the requests received. */
export function fakeServer(routes: FakeRoutes) {
  const fetch = jest.fn(async (input: RequestInfo | URL) => {
    if (!(input instanceof Request)) throw new Error('expected a Request');
    const route = routes[`${input.method} ${new URL(input.url).pathname}`];
    return route ? route(input) : new Response('not found', { status: 404 });
  });
  globalThis.fetch = fetch as typeof globalThis.fetch;
  return fetch;
}

const SESSION_KEY = {};

/** A session API client to return from a mocked `useSession`; create it after `fakeServer`. */
export function fakeSession() {
  return {
    signedIn: true,
    sessionKey: SESSION_KEY,
    ready: true,
    api: createAreaApi('http://10.0.2.2:8080', () => 'token'),
    endedBecause: null,
    signIn: async () => {},
    signOut: async () => {},
  };
}

/** Query client without retries or garbage-collection timers, which would slow or hold Jest. */
export function withQueryClient(children: ReactNode) {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: Number.POSITIVE_INFINITY },
      mutations: { gcTime: Number.POSITIVE_INFINITY },
    },
  });
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

/** A workflow of the contract, with only the fields the screens read set by the test. */
export function workflow(id: string, name: string, enabled: boolean) {
  return {
    id,
    name,
    enabled,
    version: 1,
    graph: {
      nodes: [
        { id: 'trigger', kind: 'trigger' as const, serviceId: 'github', componentId: 'new_issue' },
        {
          id: 'node_2',
          kind: 'reaction' as const,
          serviceId: 'discord',
          componentId: 'send_message',
        },
      ],
      edges: [{ from: 'trigger', to: 'node_2', branch: 'next' as const }],
    },
    createdAt: '2026-12-10T10:00:00Z',
    updatedAt: '2026-12-10T10:00:00Z',
  };
}

const component = (id: string, en: string, fr: string) => ({
  id,
  description: { en, fr },
  params: { type: 'object' as const, properties: {} },
  outputs: {},
});

/** The services {@link workflow} uses. */
export const catalogue: Schema<'About'> = {
  schema_version: 1,
  catalog_version: 'v1',
  services: [
    {
      id: 'github',
      name: { en: 'GitHub', fr: 'GitHub' },
      auth: { type: 'oauth2' },
      actions: [component('new_issue', 'New issue', 'Nouvelle issue')],
      reactions: [],
    },
    {
      id: 'discord',
      name: { en: 'Discord', fr: 'Discord' },
      auth: { type: 'oauth2' },
      actions: [],
      reactions: [component('send_message', 'Send a message', 'Envoyer un message')],
    },
  ],
};

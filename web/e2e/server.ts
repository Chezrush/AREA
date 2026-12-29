import type { Page } from '@playwright/test';
import { about, ada, lamp, weather } from '../src/test/fixtures';

const at = '2026-12-14T17:20:00Z';
const trigger = { id: 'trigger', kind: 'trigger', serviceId: 'weather', componentId: 'rain' };
const rainy = { id: 'w1', name: 'Rainy days', enabled: true, graph: { nodes: [trigger] } };
const step = { nodeId: 'trigger', serviceId: 'weather', componentId: 'rain', attempts: 1 };
const run = {
  id: 'r1',
  workflowId: 'w1',
  workflowVersion: 1,
  status: 'failed',
  createdAt: at,
  finishedAt: at,
  steps: [
    { ...step, kind: 'trigger', status: 'succeeded' },
    { ...step, nodeId: '1', kind: 'condition', branch: 'true', status: 'succeeded' },
    {
      nodeId: '2',
      kind: 'reaction',
      serviceId: 'lamp',
      componentId: 'light',
      status: 'failed',
      attempts: 3,
      errorCode: 'connection.needs_reauth',
    },
  ],
};
const connection = { id: 'c1', serviceId: 'lamp', status: 'needs_reauth', accountLabel: 'ada' };

const counts = { total: 3, succeeded: 1, failed: 2, rejected: 0, expired: 0 };
const stats = {
  from: '2026-12-13',
  to: '2026-12-14',
  ...counts,
  failureRate: 0.6667,
  longestSeconds: 80,
  days: [
    { date: '2026-12-13', total: 0, succeeded: 0, failed: 0, rejected: 0, expired: 0 },
    { date: '2026-12-14', ...counts },
  ],
  failingWorkflows: [
    { workflowId: 'w1', name: 'Rainy days', failed: 1, finished: 2 },
    { workflowId: 'w9', failed: 1, finished: 1 },
  ],
};

const answers: Record<string, object> = {
  '/v1/stats': stats,
  '/v1/auth/me': ada,
  '/v1/auth/factors': {
    totp: { enabled: false },
    recoveryCodes: { remaining: 10 },
    passkeys: [{ id: 'p1', name: 'Laptop', createdAt: at, lastUsedAt: at, synced: true }],
  },
  '/v1/connections': { items: [connection] },
  '/v1/workflows': { items: [rainy, { ...rainy, id: 'w2', name: 'Old one', enabled: false }] },
  '/v1/workflows/w1': rainy,
  '/v1/workflows/w1/runs': { items: [run] },
  '/v1/runs/r1': run,
};

/** Answers the API in the browser, for a visitor or for a logged-in user. */
export async function answerApi(page: Page, isLoggedIn: boolean) {
  const catalogue = await about([weather, lamp])().json();
  await page.route('**/api/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace('/api/', '/');
    if (path === '/about.json') return route.fulfill({ json: catalogue });
    if (!isLoggedIn) {
      return route.fulfill({ status: 401, json: { status: 401, code: 'auth.unauthenticated' } });
    }
    const json = answers[path];
    return json ? route.fulfill({ json }) : route.abort();
  });
}

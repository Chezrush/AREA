import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerApi, problem } from '@/test/fetchMock';
import { about, ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const none = { total: 0, succeeded: 0, failed: 0, rejected: 0, expired: 0 };
const counts = { ...none, total: 5, succeeded: 1, failed: 3 };
const stats = (more = {}) => ({
  from: '2026-12-17',
  to: '2026-12-23',
  ...counts,
  failureRate: 0.75,
  longestSeconds: 80,
  days: [
    { date: '2026-12-22', ...none },
    { date: '2026-12-23', ...counts },
  ],
  failingWorkflows: [{ workflowId: 'w1', name: 'Rainy days', failed: 3, finished: 4 }],
  ...more,
});
const empty = stats({
  ...none,
  failureRate: undefined,
  longestSeconds: undefined,
  days: [],
  failingWorkflows: [],
});
const server = (body: object = stats()) => ({
  '/v1/auth/me': () => Response.json(ada),
  '/about.json': about([]),
  '/v1/stats': () => Response.json(body),
});
const summary = (text: RegExp) => screen.findByText(text);
const rows = (name: string) =>
  within(screen.getByRole('table', { name }))
    .getAllByRole('row')
    .slice(1)
    .map((row) => row.textContent);

describe('ActivityPage', () => {
  afterEach(() => vi.useRealTimers());

  it('gives the numbers of the last seven days as text and tables', async () => {
    answerApi(server());
    renderAt('/activity');

    expect(await summary(/^Runs from/)).toHaveTextContent(
      'Runs from Dec 17, 2026 to Dec 23, 2026: 5. Failure rate: 75%. Longest run: 1 min 20 sec.',
    );
    expect(rows('Totals by status')).toEqual([
      'Succeeded1',
      'Failed3',
      'Rejected by a reviewer0',
      'Expired without a review0',
      'Not finished1',
    ]);
    expect(rows('Per day')).toEqual(['Dec 23, 202651300', 'Dec 22, 202600000']);

    await act(() => i18n.changeLanguage('fr'));
    expect(await summary(/^Exécutions du/)).toHaveTextContent('Taux d’échec : 75 %.');
  });

  it('says that nothing ran in an empty period', async () => {
    answerApi(server(empty));
    renderAt('/activity');

    expect(await summary(/^No run from/)).toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });

  it('asks for the chosen period, in UTC days', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true, now: new Date('2026-12-23T23:30:00Z') });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    const requests = answerApi(server());
    renderAt('/activity');
    const asked = () =>
      requests.filter(({ url }) => url.includes('/v1/stats')).map(({ url }) => new URL(url).search);
    await summary(/^Runs from/);
    expect(asked()).toEqual(['?from=2026-12-17&to=2026-12-23']);

    const later = answerApi(server(empty));
    await user.click(screen.getByRole('button', { name: /Period/ }));
    await user.click(screen.getByRole('option', { name: 'Last 30 days' }));

    expect(await summary(/^No run from/)).toBeInTheDocument();
    expect(new URL(later[0]?.url ?? '').search).toBe('?from=2026-11-24&to=2026-12-23');
  });

  it('links a failing workflow to its runs', async () => {
    const user = userEvent.setup();
    answerApi({
      ...server(),
      '/v1/workflows/w1': () => Response.json({ id: 'w1', name: 'Rainy days' }),
      '/v1/workflows/w1/runs': () => Response.json({ items: [] }),
    });
    const router = renderAt('/activity');

    await user.click(await screen.findByRole('link', { name: 'Rainy days' }));

    expect(router.state.location.pathname).toBe('/workflows/w1/runs');
  });

  it('keeps a deleted workflow in the ranking, without a link', async () => {
    const failingWorkflows = [{ workflowId: 'w9', failed: 3, finished: 4 }];
    answerApi(server(stats({ failingWorkflows })));
    renderAt('/activity');

    await summary(/^Runs from/);
    expect(rows('Workflows that fail most')).toEqual(['Deleted workflow34']);
    expect(
      within(screen.getByRole('table', { name: 'Workflows that fail most' })).queryByRole('link'),
    ).not.toBeInTheDocument();
  });

  it('says why the activity cannot be shown', async () => {
    answerApi({ ...server(), '/v1/stats': problem(503, 'engine.unavailable') });
    renderAt('/activity');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument();
  });
});

import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerApi, problem } from '@/test/fetchMock';
import { about, ada, lamp, weather } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const at = '2026-12-14T17:20:00Z';
const run = (id: string, status: string, more = {}) => ({
  id,
  workflowId: 'w1',
  workflowVersion: 1,
  status,
  createdAt: at,
  finishedAt: at,
  ...more,
});
const trigger = {
  nodeId: 'trigger',
  kind: 'trigger',
  serviceId: 'weather',
  componentId: 'rain',
  status: 'succeeded',
  attempts: 1,
};
const condition = {
  nodeId: '2',
  kind: 'condition',
  branch: 'true',
  status: 'succeeded',
  attempts: 1,
};
const reaction = { nodeId: '3', kind: 'reaction', serviceId: 'lamp', componentId: 'light' };
const success = run('r1', 'succeeded', {
  steps: [trigger, condition, { ...reaction, status: 'succeeded', attempts: 1 }],
});
const failure = run('r2', 'failed', {
  failedNodeId: '3',
  errorCode: 'connection.needs_reauth',
  steps: [
    trigger,
    { ...reaction, status: 'failed', attempts: 3, errorCode: 'connection.needs_reauth' },
  ],
});
const page = (items: object[], nextCursor?: string) => () => Response.json({ items, nextCursor });
const server = {
  '/v1/auth/me': () => Response.json(ada),
  '/about.json': about([weather, lamp]),
  '/v1/workflows/w1': () => Response.json({ id: 'w1', name: 'Rainy days' }),
  '/v1/workflows/w1/runs': page([success, failure]),
  '/v1/runs/r1': () => Response.json(success),
  '/v1/runs/r2': () => Response.json(failure),
};
const opener = (name: RegExp) => screen.findByRole('button', { name });
/** Text of each step, without the letters that draw its service. */
const steps = () =>
  within(screen.getByRole('group'))
    .getAllByRole('listitem')
    .map((item) => {
      const copy = item.cloneNode(true) as HTMLElement;
      for (const drawing of copy.querySelectorAll('[aria-hidden]')) drawing.remove();
      return copy.textContent;
    });

describe('RunsPage', () => {
  afterEach(() => vi.useRealTimers());

  it('shows the steps of a run on request, with the branch taken', async () => {
    const user = userEvent.setup();
    const requests = answerApi(server);
    renderAt('/workflows/w1/runs');

    expect(
      await screen.findByRole('heading', { level: 1, name: 'History: Rainy days' }),
    ).toBeInTheDocument();
    const button = await opener(/^Succeeded Dec 14, 2026/);
    expect(button).toHaveAttribute('aria-expanded', 'false');
    expect(requests.some(({ url }) => url.includes('/runs/r1'))).toBe(false);

    button.focus();
    await user.keyboard('{Enter}');
    expect(await screen.findByText('If yes')).toBeInTheDocument();
    expect(steps()).toEqual([
      'TriggerWeather · It starts to rainSucceeded',
      'ConditionIf yesSucceeded',
      'ReactionLamp · Light the lampSucceeded',
    ]);
  });

  it('names a review step, which has no service', async () => {
    const review = { nodeId: '2', kind: 'review', status: 'succeeded', attempts: 1 };
    const reviewed = run('r1', 'succeeded', { steps: [trigger, review] });
    answerApi({
      ...server,
      '/v1/workflows/w1/runs': page([reviewed]),
      '/v1/runs/r1': () => Response.json(reviewed),
    });
    renderAt('/workflows/w1/runs');

    await userEvent.click(await opener(/^Succeeded/));
    expect(await screen.findByText('Review')).toBeInTheDocument();
    expect(steps()).toEqual(['TriggerWeather · It starts to rainSucceeded', 'ReviewSucceeded']);
  });

  it('says that a review step waits for an answer', async () => {
    const review = { nodeId: '2', kind: 'review', status: 'running', attempts: 1 };
    const waiting = run('r1', 'suspended', { steps: [trigger, review] });
    answerApi({
      ...server,
      '/v1/workflows/w1/runs': page([waiting]),
      '/v1/runs/r1': () => Response.json(waiting),
    });
    renderAt('/workflows/w1/runs');

    await userEvent.click(await opener(/^Waiting for a review/));
    expect(await screen.findByText('Review')).toBeInTheDocument();
    expect(steps()[1]).toBe('ReviewWaiting for a review');
  });

  it('names the step that failed and says why, in French too', async () => {
    const user = userEvent.setup();
    answerApi(server);
    renderAt('/workflows/w1/runs');

    await user.click(await opener(/Failed/));
    expect(await screen.findByText(/Connect it again on the Services page/)).toBeInTheDocument();
    expect(steps()[1]).toMatch(/^ReactionLamp · Light the lampFailed3 attempts.*Connect it again/);

    await act(() => i18n.changeLanguage('fr'));
    expect(steps()[1]).toMatch(/^RéactionLampe · Allumer la lampeÉchoué3 tentatives/);
    expect(await opener(/^Échoué 14 déc\. 2026/)).toBeInTheDocument();
  });

  it('gives the reason of a failure that belongs to no step', async () => {
    const user = userEvent.setup();
    const lost = run('r1', 'failed', { errorCode: 'engine.unavailable', steps: [trigger] });
    answerApi({
      ...server,
      '/v1/workflows/w1/runs': page([lost]),
      '/v1/runs/r1': () => Response.json(lost),
    });
    renderAt('/workflows/w1/runs');

    await user.click(await opener(/Failed/));

    expect(await screen.findByText(/AREA could not run this step/)).toBeInTheDocument();
  });

  it('shows a new run by itself', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    answerApi({ ...server, '/v1/workflows/w1/runs': page([]) });
    renderAt('/workflows/w1/runs');
    expect(await screen.findByText(/has not run yet/)).toBeInTheDocument();

    answerApi(server);
    await act(() => vi.advanceTimersByTimeAsync(10_000));

    expect(await opener(/Succeeded/)).toBeInTheDocument();
  });

  it('shows the next page, and moves focus to its first run', async () => {
    const user = userEvent.setup();
    const pages = [page([success], 'next'), page([failure])];
    answerApi({
      ...server,
      '/v1/workflows/w1/runs': () => pages.shift()?.() ?? Response.error(),
    });
    renderAt('/workflows/w1/runs');

    await user.click(await screen.findByRole('button', { name: 'Show more' }));

    expect(await opener(/Failed/)).toHaveFocus();
  });

  it('explains that the workflow does not exist', async () => {
    const missing = problem(404, 'workflow.not_found');
    answerApi({ ...server, '/v1/workflows/w1': missing, '/v1/workflows/w1/runs': missing });
    renderAt('/workflows/w1/runs');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /This workflow does not exist/,
    );
  });
});

import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerApi, problem } from '@/test/fetchMock';
import { about, ada, weather } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const rainy = {
  id: 'w1',
  name: 'Rainy days',
  enabled: true,
  graph: {
    nodes: [
      { id: 'trigger', kind: 'trigger', serviceId: 'weather', componentId: 'rain', params: {} },
      // Neither has a service to show.
      { id: 'c', kind: 'condition' },
      { id: 'r', kind: 'review' },
    ],
    edges: [],
  },
};
const other = { ...rainy, id: 'w2', name: 'Old one', enabled: false };
const page = (items: object[], nextCursor?: string) => () => Response.json({ items, nextCursor });
const server = {
  '/v1/auth/me': () => Response.json(ada),
  '/about.json': about([weather]),
  'GET /v1/workflows': page([rainy, other]),
};
const toggle = (name: string) => screen.findByRole('switch', { name: `Enable ${name}` });

describe('WorkflowsPage', () => {
  it('lists the workflows with what starts them and their state in text, in both languages', async () => {
    answerApi(server);
    renderAt('/workflows');

    expect(await toggle('Rainy days')).toBeChecked();
    expect(await toggle('Old one')).not.toBeChecked();
    const [first, second] = screen.getAllByRole('article').map((item) => within(item));
    expect(first?.getByText('Weather · It starts to rain')).toBeInTheDocument();
    expect(first?.getByRole('img', { name: 'Weather' })).toBeInTheDocument();
    expect(first?.getByText('Enabled')).toBeInTheDocument();
    expect(second?.getByText('Disabled')).toBeInTheDocument();
    expect(first?.getByRole('link', { name: 'History: Rainy days' })).toHaveAttribute(
      'href',
      '/workflows/w1/runs',
    );

    await act(() => i18n.changeLanguage('fr'));
    expect(screen.getByRole('switch', { name: 'Activer Rainy days' })).toBeInTheDocument();
    expect(first?.getByText('Météo · Il commence à pleuvoir')).toBeInTheDocument();
    expect(first?.getByText('Activé')).toBeInTheDocument();
  });

  it('invites the user to create a first workflow', async () => {
    answerApi({ ...server, 'GET /v1/workflows': page([]) });
    renderAt('/workflows');

    expect(await screen.findByText(/no workflows yet/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'New workflow' })).toHaveAttribute(
      'href',
      '/workflows/new',
    );
  });

  it('enables and disables a workflow with the keyboard', async () => {
    const user = userEvent.setup();
    let enabled = true;
    const requests = answerApi({
      ...server,
      'PATCH /v1/workflows/w1': () => {
        enabled = !enabled;
        return Response.json({ ...rainy, enabled });
      },
    });
    renderAt('/workflows');
    const rainySwitch = await toggle('Rainy days');

    rainySwitch.focus();
    await user.keyboard(' ');
    await waitFor(() => expect(rainySwitch).not.toBeChecked());
    expect(rainySwitch).toHaveFocus();
    await user.keyboard(' ');
    await waitFor(() => expect(rainySwitch).toBeChecked());

    const sent = requests.filter(({ method }) => method === 'PATCH');
    expect(await Promise.all(sent.map((request) => request.json()))).toEqual([
      { enabled: false },
      { enabled: true },
    ]);
  });

  it('keeps the state and says why when the change fails', async () => {
    const user = userEvent.setup();
    answerApi({ ...server, 'PATCH /v1/workflows/w2': problem(503, 'server.unavailable') });
    renderAt('/workflows');

    await user.click(await toggle('Old one'));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      /Old one could not be changed\. The service is not available/,
    );
    expect(await toggle('Old one')).not.toBeChecked();
  });

  it('shows the next page, and moves focus to its first workflow', async () => {
    const user = userEvent.setup();
    const pages = [page([rainy], 'next'), page([other])];
    const requests = answerApi({
      ...server,
      'GET /v1/workflows': () => pages.shift()?.() ?? Response.error(),
    });
    renderAt('/workflows');

    await user.click(await screen.findByRole('button', { name: 'Show more' }));

    expect(await screen.findByRole('link', { name: 'Old one' })).toHaveFocus();
    expect(screen.queryByRole('button', { name: 'Show more' })).not.toBeInTheDocument();
    expect(requests.at(-1)?.url).toContain('cursor=next');
  });

  it('explains that the list cannot be loaded, and can retry', async () => {
    const user = userEvent.setup();
    answerApi({ ...server, 'GET /v1/workflows': problem(503, 'server.unavailable') });
    renderAt('/workflows');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /not available right now/,
    );
    answerApi(server);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await toggle('Rainy days')).toBeInTheDocument();
  });

  it('shows the ids of a trigger that is not in the catalogue any more', async () => {
    answerApi({ ...server, '/about.json': about([]) });
    renderAt('/workflows');

    expect(await screen.findAllByText('weather · rain')).toHaveLength(2);
  });
});

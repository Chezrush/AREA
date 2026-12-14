import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { i18n } from '@/i18n/i18n';
import { answerApi, problem } from '@/test/fetchMock';
import { ada } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

const text = (en: string, fr = en) => ({ en, fr });
const component = (id: string, description: object) => ({
  id,
  description,
  params: { type: 'object', properties: {} },
  outputs: {},
});

// Services that no provider of the product has: the page can only know them from the server.
const weather = {
  id: 'weather',
  name: text('Weather', 'Météo'),
  description: text('Follow the sky', 'Suivre le ciel'),
  auth: { type: 'none' },
  actions: [component('rain', text('It starts to rain', 'Il commence à pleuvoir'))],
  reactions: [],
};
const lamp = {
  id: 'lamp',
  name: text('Lamp', 'Lampe'),
  auth: { type: 'oauth2' },
  actions: [],
  reactions: [component('light', text('Light the lamp', 'Allumer la lampe'))],
};
const connected = {
  id: '0193c1de-0000-7000-8000-000000000002',
  serviceId: 'lamp',
  status: 'connected',
  accountLabel: 'ada-lamp',
  createdAt: '2026-12-14T10:00:00Z',
};

const about = (services: object[], schema_version = 1) => ({
  '/about.json': () => Response.json({ schema_version, catalog_version: 'v1', services }),
});
const connections = (...items: object[]) => ({
  '/v1/connections': () => Response.json({ items }),
});
const loggedIn = { '/v1/auth/me': () => Response.json(ada) };

const card = async (name: string) => {
  const title = await screen.findByRole('heading', { level: 2, name });
  return within(title.closest('article') as HTMLElement);
};

describe('ServicesPage', () => {
  it('shows every service the server declares, with its actions and reactions', async () => {
    answerApi({ ...loggedIn, ...about([weather, lamp]), ...connections() });
    renderAt('/services');

    const first = await card('Weather');
    expect(first.getByText('Follow the sky')).toBeInTheDocument();
    expect(first.getByText('No account needed')).toBeInTheDocument();
    expect(first.getByRole('listitem')).toHaveTextContent('It starts to rain');
    expect(first.getAllByRole('heading', { level: 3 })).toHaveLength(1);
    expect((await card('Lamp')).getByRole('listitem')).toHaveTextContent('Light the lamp');
    expect(document.title).toBe('Services · AREA');
  });

  it('uses the texts of the server in the language of the interface', async () => {
    answerApi({ ...loggedIn, ...about([weather]), ...connections() });
    renderAt('/services');
    await card('Weather');

    await act(() => i18n.changeLanguage('fr'));

    expect((await card('Météo')).getByText('Il commence à pleuvoir')).toBeInTheDocument();
  });

  it.each([
    ['Not connected', []],
    ['Connected · account ada-lamp', [connected]],
    ['To reconnect · account ada-lamp', [{ ...connected, status: 'needs_reauth' }]],
  ])('writes the connection as "%s"', async (status, items) => {
    answerApi({ ...loggedIn, ...about([lamp]), ...connections(...items) });
    renderAt('/services');

    expect(await (await card('Lamp')).findByText(status)).toBeInTheDocument();
  });

  it('says when the catalogue is empty', async () => {
    answerApi({ ...loggedIn, ...about([]), ...connections() });
    renderAt('/services');

    expect(await screen.findByText('No service is available yet.')).toHaveAttribute(
      'role',
      'status',
    );
  });

  it('explains that the server is down, and can try again', async () => {
    const user = userEvent.setup();
    const down = problem(503, 'server.unavailable');
    answerApi({ ...loggedIn, '/about.json': down, ...connections() });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /not available right now/,
    );
    answerApi({ ...loggedIn, ...about([lamp]), ...connections() });
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect((await card('Lamp')).getByText('Not connected')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('refuses a version of the catalogue that it cannot read', async () => {
    answerApi({ ...loggedIn, ...about([lamp], 2), ...connections() });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /does not support the version/,
    );
    expect(screen.queryByRole('heading', { level: 2 })).not.toBeInTheDocument();
  });

  it('keeps the catalogue, without a status, when the connections cannot be read', async () => {
    const down = problem(503, 'server.unavailable');
    answerApi({ ...loggedIn, ...about([lamp]), '/v1/connections': down });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /which services you have connected/,
    );
    expect((await card('Lamp')).queryByText('Not connected')).not.toBeInTheDocument();
  });

  it('is in the navigation of a logged-in user', async () => {
    const user = userEvent.setup();
    answerApi({ ...loggedIn, ...about([lamp]), ...connections() });
    renderAt('/');

    await user.click(await screen.findByRole('link', { name: 'Services' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Services' })).toHaveFocus();
    expect(screen.getByRole('link', { name: 'Services' })).toHaveAttribute('aria-current', 'page');
  });
});

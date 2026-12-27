import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { leaveTo } from '@/app/leaveTo';
import { i18n } from '@/i18n/i18n';
import { answerApi, problem } from '@/test/fetchMock';
import { about, ada, lamp, weather } from '@/test/fixtures';
import { renderAt } from '@/test/renderAt';

// jsdom cannot leave the page.
vi.mock('@/app/leaveTo');

const connected = {
  id: '0193c1de-0000-7000-8000-000000000002',
  serviceId: 'lamp',
  status: 'connected',
  accountLabel: 'ada-lamp',
  createdAt: '2026-12-14T10:00:00Z',
};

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
    answerApi({ ...loggedIn, '/about.json': about([weather, lamp]), ...connections() });
    renderAt('/services');

    const first = await card('Weather');
    expect(first.getByText('Follow the sky')).toBeInTheDocument();
    expect(first.getByText('No account needed')).toBeInTheDocument();
    expect(first.getByRole('listitem')).toHaveTextContent('It starts to rain');
    expect(first.getByRole('list', { name: 'Actions that start a workflow' })).toBeInTheDocument();
    expect(first.getAllByRole('heading', { level: 3 })).toHaveLength(1);
    expect((await card('Lamp')).getByRole('listitem')).toHaveTextContent('Light the lamp');
    await waitFor(() => expect(document.title).toBe('Services · AREA'));
  });

  it('uses the texts of the server in the language of the interface', async () => {
    answerApi({ ...loggedIn, '/about.json': about([weather]), ...connections() });
    renderAt('/services');
    await card('Weather');

    await act(() => i18n.changeLanguage('fr'));

    expect((await card('Météo')).getByText('Il commence à pleuvoir')).toBeInTheDocument();
  });

  it.each([
    ['Not connected', undefined, []],
    ['Connected', 'Account ada-lamp', [connected]],
    ['To reconnect', 'Account ada-lamp', [{ ...connected, status: 'needs_reauth' }]],
  ])('writes the connection as "%s", with its account: %s', async (status, account, items) => {
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections(...items) });
    renderAt('/services');

    const lampCard = await card('Lamp');
    expect(await lampCard.findByText(status)).toBeInTheDocument();
    expect(lampCard.queryByText(/^Account/)?.textContent).toBe(account);
  });

  it('says when the catalogue is empty', async () => {
    answerApi({ ...loggedIn, '/about.json': about([]), ...connections() });
    renderAt('/services');

    const message = await screen.findByText('No service is available yet.');
    expect(message.closest('[role="status"]')).toBeInTheDocument();
  });

  it('explains that the server is down, and can try again', async () => {
    const user = userEvent.setup();
    const down = problem(503, 'server.unavailable');
    answerApi({ ...loggedIn, '/about.json': down, ...connections() });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /not available right now/,
    );
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections() });
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect((await card('Lamp')).getByText('Not connected')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('refuses a version of the catalogue that it cannot read', async () => {
    answerApi({ ...loggedIn, '/about.json': about([lamp], 2), ...connections() });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /does not support the version/,
    );
    expect(screen.queryByRole('heading', { level: 2 })).not.toBeInTheDocument();
  });

  it('keeps the catalogue, without a status, when the connections cannot be read', async () => {
    const down = problem(503, 'server.unavailable');
    answerApi({ ...loggedIn, '/about.json': about([lamp]), '/v1/connections': down });
    renderAt('/services');

    expect(await screen.findByRole('alert', {}, { timeout: 3000 })).toHaveTextContent(
      /which services you have connected/,
    );
    expect((await card('Lamp')).queryByText('Not connected')).not.toBeInTheDocument();
  });

  it('is in the navigation of a logged-in user', async () => {
    const user = userEvent.setup();
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections() });
    renderAt('/');

    await user.click(await screen.findByRole('link', { name: 'Services' }));

    expect(await screen.findByRole('heading', { level: 1, name: 'Services' })).toHaveFocus();
    expect(screen.getByRole('link', { name: 'Services' })).toHaveAttribute('aria-current', 'page');
  });
});

describe('connecting a service', () => {
  const provider = 'https://lamp.example/authorize?state=abc';
  const start = { 'POST /v1/connections': () => Response.json({ authorizationUrl: provider }) };

  beforeEach(() => {
    vi.mocked(leaveTo).mockReset();
  });

  it('sends the user to the service', async () => {
    const user = userEvent.setup();
    const requests = answerApi({
      ...loggedIn,
      '/about.json': about([lamp]),
      ...connections(),
      ...start,
    });
    renderAt('/services');

    await user.click(await screen.findByRole('button', { name: 'Connect Lamp' }));

    await waitFor(() => expect(leaveTo).toHaveBeenCalledExactlyOnceWith(provider));
    const sent = requests.find(({ method }) => method === 'POST');
    expect(await sent?.json()).toEqual({ serviceId: 'lamp' });
  });

  it.each([
    ['Change the Lamp account', 'connected'],
    ['Reconnect Lamp', 'needs_reauth'],
  ])('offers "%s" when the connection is %s', async (name, status) => {
    answerApi({
      ...loggedIn,
      '/about.json': about([lamp]),
      ...connections({ ...connected, status }),
    });
    renderAt('/services');

    expect(await screen.findByRole('button', { name })).toBeInTheDocument();
  });

  it('offers nothing for a service that needs no account', async () => {
    answerApi({ ...loggedIn, '/about.json': about([weather]), ...connections() });
    renderAt('/services');

    expect((await card('Weather')).queryByRole('button')).not.toBeInTheDocument();
  });

  it.each([
    ['the server refuses', problem(503, 'provider.unavailable')],
    ['the address is not https', () => Response.json({ authorizationUrl: 'javascript:alert(1)' })],
  ])('stays on the page and says why when %s', async (_case, answer) => {
    const user = userEvent.setup();
    const routes = { ...loggedIn, '/about.json': about([lamp]), ...connections() };
    answerApi({ ...routes, 'POST /v1/connections': answer });
    renderAt('/services');

    await user.click(await screen.findByRole('button', { name: 'Connect Lamp' }));

    expect(await (await card('Lamp')).findByRole('alert')).toHaveTextContent(/cannot be reached/);
    expect(leaveTo).not.toHaveBeenCalled();
  });
});

describe('coming back from a service', () => {
  it('says that the service is connected, then cleans the address', async () => {
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections(connected) });
    const router = renderAt('/services?connected=lamp');

    await screen.findByRole('heading', { level: 1 });
    const region = document.querySelector('[role="status"].empty\\:absolute');
    const message = await screen.findByText('Lamp is connected.');
    // The region was there before its message: screen readers only announce a change.
    expect(region).toContainElement(message);
    expect(router.state.location.search).toBe('');
  });

  it('does not believe an address that the connections contradict', async () => {
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections() });
    renderAt('/services?connected=lamp');

    expect(await screen.findByText('Not connected')).toBeInTheDocument();
    expect(screen.queryByText('Lamp is connected.')).not.toBeInTheDocument();
  });

  it.each([
    ['connection.consent_refused', /You refused the access/],
    ['connection.invalid_state', /has expired or was already used/],
    ['connection.exchange_failed', /did not give access/],
    ['not a code', /Something went wrong/],
  ])('explains %s', async (code, message) => {
    answerApi({ ...loggedIn, '/about.json': about([lamp]), ...connections() });
    const router = renderAt(`/services?error=${encodeURIComponent(code)}`);

    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(router.state.location.search).toBe('');
  });
});

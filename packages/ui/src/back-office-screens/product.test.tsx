import { composeStories } from '@storybook/react-vite';
import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as approvals from './Approvals.stories';
import * as beta from './Beta.stories';
import * as configuration from './Configuration.stories';
import * as flag from './Flag.stories';
import * as flags from './Flags.stories';
import * as gdpr from './Gdpr.stories';
import * as incident from './Incident.stories';
import * as incidents from './Incidents.stories';
import * as links from './Links.stories';
import * as notifications from './Notifications.stories';
import * as team from './Team.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const user = () => userEvent.setup();
const press = (who: ReturnType<typeof user>, name: string | RegExp) =>
  who.click(screen.getByRole('button', { name }));

describe('back-office screens', () => {
  it('filters the flags and kills one', async () => {
    const { Default } = composeStories(flags);
    const who = user();
    render(<Default />);
    await who.type(screen.getByRole('searchbox'), 'webhooks');
    expect(screen.queryByText('New builder')).toBeNull();
    await press(who, 'Kill');
    await press(who, 'Kill now');
    expect(
      within(screen.getByRole('row', { name: /Signed webhooks/ })).getByText('Killed'),
    ).toBeDefined();
  });

  it('moves a flag to everyone', async () => {
    const { Default } = composeStories(flag);
    const who = user();
    render(<Default />);
    await press(who, 'Move to 100 %');
    await who.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Move to 100 %' }),
    );
    expect(screen.queryByRole('button', { name: 'Move to 100 %' })).toBeNull();
  });

  it('saves the changed settings', async () => {
    const { Default } = composeStories(configuration);
    const who = user();
    render(<Default />);
    await press(who, 'Save 2 changes');
    await press(who, 'Save');
    expect(screen.getByRole('button', { name: 'Save 0 changes' })).toBeDefined();
  });

  it('requires a reason to refuse a request', async () => {
    const { Default } = composeStories(approvals);
    const who = user();
    render(<Default />);
    await who.click(screen.getAllByRole('button', { name: 'Refuse' })[0] as HTMLElement);
    const dialog = within(screen.getByRole('dialog'));
    expect(dialog.getByRole('button', { name: 'Refuse' }).hasAttribute('disabled')).toBe(true);
    await who.type(dialog.getByRole('textbox'), 'Not verified');
    await who.click(dialog.getByRole('button', { name: 'Refuse' }));
    expect(screen.queryByText('Delete the account of Théo Lambert')).toBeNull();
  });

  it('asks for the exact words before sending to everyone', async () => {
    const { SendToEveryone } = composeStories(notifications);
    const who = user();
    render(<SendToEveryone />);
    const send = () => screen.getByRole('button', { name: 'Propose the sending' });
    expect(send().hasAttribute('disabled')).toBe(true);
    await who.type(screen.getByRole('textbox', { name: /To confirm/ }), 'All users');
    expect(send().hasAttribute('disabled')).toBe(false);
  });

  it('turns the maintenance mode on', async () => {
    const { Default } = composeStories(incidents);
    const who = user();
    render(<Default />);
    await press(who, 'Turn on maintenance mode');
    await who.type(screen.getByRole('textbox', { name: /To confirm/ }), 'maintenance');
    await who.click(
      within(screen.getByRole('alertdialog')).getByRole('button', {
        name: 'Turn on maintenance mode',
      }),
    );
    expect(
      screen.getAllByRole('button', { name: 'Leave maintenance mode' }).length,
    ).toBeGreaterThan(0);
  });

  it('publishes an update of an incident', async () => {
    const { Default } = composeStories(incident);
    const who = user();
    render(<Default />);
    await who.type(screen.getByRole('textbox', { name: 'New update' }), 'Back to normal soon.');
    await press(who, 'Publish the update');
    expect(screen.getAllByText('Back to normal soon.').length).toBeGreaterThan(0);
  });

  it('accepts an application to a beta programme', async () => {
    const { Programme } = composeStories(beta);
    const who = user();
    render(<Programme />);
    await who.click(screen.getAllByRole('button', { name: 'Accept' })[0] as HTMLElement);
    expect(screen.getByRole('heading', { name: 'Applications · 1' })).toBeDefined();
  });

  it('confirms a deletion once the address is typed', async () => {
    const { DeletionReady } = composeStories(gdpr);
    const who = user();
    render(<DeletionReady />);
    await press(who, 'Confirm the deletion');
    await who.type(screen.getByRole('textbox'), 'theo@example.com');
    await press(who, 'Delete for good');
    expect(screen.getByText(/The account is gone/)).toBeDefined();
  });

  it('creates a role that joins the matrix', async () => {
    const { NewRole } = composeStories(team);
    const who = user();
    render(<NewRole />);
    await press(who, 'Create the role');
    expect(screen.getByRole('columnheader', { name: 'Beta and support' })).toBeDefined();
  });

  it('reorders the links and refuses http', async () => {
    const { Default } = composeStories(links);
    const who = user();
    render(<Default />);
    await press(who, 'Move GlitchTip up');
    expect(screen.getByRole('button', { name: 'Move GlitchTip up' }).hasAttribute('disabled')).toBe(
      true,
    );
    await press(who, 'Add a link');
    await who.type(screen.getByRole('textbox', { name: 'Address' }), 'http://x');
    expect(screen.getByText(/must start with https/)).toBeDefined();
  });
});

import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createElement, type FC } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as stories from './User.stories';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const show = () => render(createElement(stories.Default.render as FC));
const press = (name: string | RegExp) => userEvent.click(screen.getByRole('button', { name }));

describe('User screen', () => {
  it('disables the account after a confirmation', async () => {
    show();
    await press('Disable the account');
    const dialog = screen.getByRole('alertdialog');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Disable the account' }));
    expect(screen.getByRole('button', { name: 'Reactivate the account' })).toBeDefined();
    expect(screen.getByText('Disabled')).toBeDefined();
  });

  it('proposes a deletion once the address is exact', async () => {
    show();
    await press('Delete the account');
    const confirm = screen.getByRole('button', { name: 'Propose the deletion' });
    expect(confirm.hasAttribute('disabled')).toBe(true);
    await userEvent.type(screen.getByRole('textbox', { name: /To confirm/ }), 'lea@example.com');
    await userEvent.click(confirm);
    expect(screen.getByText('Account deletion proposed')).toBeDefined();
  });

  it('asks for a reason and a ticket before an access', async () => {
    show();
    await press('Access the account');
    await press('Open read only');
    expect(screen.getByText(/Write why you open this account/)).toBeDefined();
    await userEvent.type(screen.getByRole('textbox', { name: /^Reason/ }), 'Twitch lives');
    await userEvent.type(screen.getByRole('textbox', { name: /Support ticket/ }), 'SUP-2318');
    await press('Open read only');
    expect(screen.getByText(/Session opened in a new tab/)).toBeDefined();
  });

  it('changes of tab and filters the timeline', async () => {
    show();
    await userEvent.click(screen.getByRole('tab', { name: /Timeline/ }));
    await userEvent.click(screen.getByRole('radio', { name: /GDPR/ }));
    expect(screen.getByText('GDPR request: export of their data')).toBeDefined();
    expect(screen.queryByText('Sign-in on the iOS app')).toBeNull();
    await userEvent.click(screen.getByRole('tab', { name: /Devices/ }));
    expect(screen.getByText('Pixel 8 · Android 16')).toBeDefined();
  });
});

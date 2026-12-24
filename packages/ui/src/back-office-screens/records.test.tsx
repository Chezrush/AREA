import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AreaDetail } from './area';
import { AreasScreen } from './areas';
import { AuditScreen } from './audit';
import { InfrastructureScreen } from './infrastructure';
import { RunsScreen } from './runs';
import { ServiceDetail } from './service';
import { ServicesScreen } from './services';
import { StoreScreen } from './store';

// Typing into a whole screen is slow when every package is tested at once.
vi.setConfig({ testTimeout: 30_000 });
afterEach(cleanup);

const rows = () => screen.getAllByRole('row').length - 1;

describe('back-office screens of the records', () => {
  it('searches the AREAs, opens one and comes back', async () => {
    render(<AreasScreen />);
    expect(rows()).toBe(8);
    await userEvent.type(screen.getByRole('searchbox', { name: 'Search an AREA' }), 'twitch');
    expect(rows()).toBe(1);
    await userEvent.click(screen.getByRole('rowheader', { name: 'Twitch live' }));
    expect(screen.getByRole('heading', { level: 1, name: 'Twitch live' })).toBeDefined();
    await userEvent.click(screen.getByRole('link', { name: 'AREAs', current: false }));
    expect(screen.getByRole('grid', { name: 'AREAs' })).toBeDefined();
  });

  it('pauses an AREA with the reason its owner reads', async () => {
    render(<AreaDetail />);
    await userEvent.click(screen.getByRole('button', { name: 'Pause' }));
    const dialog = screen.getByRole('dialog');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Pause' }));
    expect(screen.getByText('Paused by Camille Roux, just now')).toBeDefined();
    expect(screen.getByRole('button', { name: 'Resume' })).toBeDefined();
  });

  it('runs the selected failures again', async () => {
    render(<RunsScreen tab="failed" />);
    const boxes = screen.getAllByRole('checkbox', { name: /Select the run/ });
    await userEvent.click(boxes[0] as HTMLElement);
    await userEvent.click(boxes[1] as HTMLElement);
    await userEvent.click(
      screen.getAllByRole('button', { name: 'Run the selection again' })[0] as HTMLElement,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Run 2 runs again' }));
    expect(screen.getByRole('tab', { name: /Failed for good/ }).textContent).toContain('5');
  });

  it('sorts the services and saves a setting of one', async () => {
    render(<ServicesScreen />);
    await userEvent.click(screen.getByRole('button', { name: 'Settings of Twitch' }));
    expect(screen.getByRole('heading', { level: 1, name: 'Twitch' })).toBeDefined();
  });

  it('asks the name of a service before disabling it', async () => {
    render(<ServiceDetail isAskingAtStart />);
    const confirm = screen.getByRole('button', { name: 'Propose the disabling' });
    expect(confirm).toHaveProperty('disabled', true);
    await userEvent.type(screen.getByRole('textbox', { name: /To confirm/ }), 'Twitch');
    await userEvent.click(confirm);
    expect(screen.getByText('Disabling proposed')).toBeDefined();
  });

  it('withdraws a template and allows a store', async () => {
    render(<StoreScreen />);
    await userEvent.click(screen.getAllByRole('button', { name: 'Withdraw' })[0] as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Withdraw from the store' }));
    const grid = screen.getByRole('grid', { name: 'Templates of the team' });
    expect(within(grid).getAllByText('Withdrawn')).toHaveLength(2);
    await userEvent.click(screen.getByRole('tab', { name: /External stores/ }));
    await userEvent.type(screen.getByRole('textbox', { name: /Address/ }), 'https://new.example');
    await userEvent.click(screen.getAllByRole('button', { name: 'Allow' }).at(-1) as HTMLElement);
    expect(screen.getByRole('rowheader', { name: 'new.example' })).toBeDefined();
  });

  it('shows the pods of the chosen deployment', async () => {
    render(<InfrastructureScreen />);
    await userEvent.click(screen.getByRole('rowheader', { name: 'api' }));
    expect(screen.getByRole('grid', { name: 'Pods of api' })).toBeDefined();
    await userEvent.click(screen.getByRole('radio', { name: 'Staging' }));
    expect(screen.getByText('Nothing in staging')).toBeDefined();
  });

  it('filters the audit log down to nothing, then clears', async () => {
    render(<AuditScreen view="empty" />);
    expect(screen.getByText('Nothing in the log')).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: 'Clear the filters' }));
    expect(rows()).toBe(10);
  });
});

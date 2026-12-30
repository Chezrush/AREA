import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Button } from './Button';
import { Menu } from './Menu';

afterEach(cleanup);

describe('Menu', () => {
  it('reports the chosen command', async () => {
    const onAction = vi.fn();
    render(
      <Menu
        trigger={<Button label="Actions" />}
        items={[{ id: 'copy', label: 'Duplicate' }]}
        onAction={onAction}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Actions' }));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Duplicate' }));
    expect(onAction).toHaveBeenCalledExactlyOnceWith('copy');
  });

  it('puts commands under the title of their group', async () => {
    const onAction = vi.fn();
    render(
      <Menu
        trigger={<Button label="Insert" />}
        groups={[{ id: 'trigger', label: 'Trigger', items: [{ id: 'city', label: 'City' }] }]}
        onAction={onAction}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Insert' }));
    expect(screen.getByRole('group', { name: 'Trigger' })).toBeDefined();
    await userEvent.click(screen.getByRole('menuitem', { name: 'City' }));
    expect(onAction).toHaveBeenCalledExactlyOnceWith('city');
  });
});

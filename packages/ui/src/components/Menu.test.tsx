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
});

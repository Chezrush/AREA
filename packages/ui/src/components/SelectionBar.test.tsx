import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SelectionBar } from './SelectionBar';

afterEach(cleanup);

describe('SelectionBar', () => {
  it('announces the count and clears the selection', async () => {
    const onClear = vi.fn();
    render(
      <SelectionBar countLabel="3 selected" clearLabel="Clear" onClear={onClear} actions={null} />,
    );
    expect(screen.getByRole('status').textContent).toBe('3 selected');
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(onClear).toHaveBeenCalledOnce();
  });
});

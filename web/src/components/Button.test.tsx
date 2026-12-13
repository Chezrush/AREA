import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { FormEvent } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { Button } from './Button';

function renderForm(isPending: boolean) {
  const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());
  render(
    <form onSubmit={onSubmit}>
      <Button type="submit" isPending={isPending} pendingLabel="Logging in…">
        Log in
      </Button>
    </form>,
  );
  return onSubmit;
}

describe('Button', () => {
  it('submits its form with the keyboard', async () => {
    const user = userEvent.setup();
    const onSubmit = renderForm(false);

    await user.tab();
    expect(screen.getByRole('button', { name: 'Log in' })).toHaveFocus();
    await user.keyboard('{Enter}');

    expect(onSubmit).toHaveBeenCalledOnce();
  });

  it('says it is pending, keeps focus and does not submit again', async () => {
    const user = userEvent.setup();
    const onSubmit = renderForm(true);

    await user.tab();
    const button = screen.getByRole('button', { name: 'Logging in…' });
    expect(button).toHaveFocus();
    await user.click(button);
    await user.keyboard('{Enter}');

    expect(onSubmit).not.toHaveBeenCalled();
  });
});

import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Checkbox } from './Checkbox';

afterEach(cleanup);

describe('Checkbox', () => {
  it('is ticked through its label', async () => {
    const onChange = vi.fn();
    render(<Checkbox label="Remember me" onChange={onChange} />);
    await userEvent.click(screen.getByText('Remember me'));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });

  it('lets a required box be submitted empty, and shows the error it is given', async () => {
    const onSubmit = vi.fn((event: { preventDefault: () => void }) => event.preventDefault());
    render(
      <form onSubmit={onSubmit}>
        <Checkbox label="Terms" isRequired error="Accept the terms" />
        <button type="submit">Send</button>
      </form>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Send' }));
    expect(onSubmit).toHaveBeenCalledOnce();
    const id = screen.getByRole('checkbox', { name: 'Terms' }).getAttribute('aria-describedby');
    expect(document.getElementById(id ?? '')?.textContent).toBe('Accept the terms');
  });

  it('is ticked with the space bar', async () => {
    const onChange = vi.fn();
    render(<Checkbox label="Keep a copy" onChange={onChange} />);
    await userEvent.tab();
    await userEvent.keyboard(' ');
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });
});

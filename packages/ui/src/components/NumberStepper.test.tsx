import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { NumberStepper } from './NumberStepper';

afterEach(cleanup);

describe('NumberStepper', () => {
  it('steps within its range', async () => {
    const onChange = vi.fn();
    render(
      <NumberStepper
        aria-labelledby="name"
        value={4}
        onChange={onChange}
        minValue={1}
        maxValue={4}
        unit="days"
        decrementLabel="Fewer"
        incrementLabel="More"
      />,
    );
    expect(screen.getByRole('button', { name: /More/ })).toHaveProperty('disabled', true);
    await userEvent.click(screen.getByRole('button', { name: /Fewer/ }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(3);
  });

  it('keeps the last number when the field is emptied', async () => {
    const onChange = vi.fn();
    render(
      <NumberStepper
        aria-labelledby="name"
        value={4}
        onChange={onChange}
        minValue={1}
        maxValue={9}
        decrementLabel="Fewer"
        incrementLabel="More"
      />,
    );
    const input = screen.getByRole<HTMLInputElement>('textbox');
    await userEvent.clear(input);
    await userEvent.tab();
    expect(onChange).not.toHaveBeenCalled();
    expect(input.value).toBe('4');
  });
});

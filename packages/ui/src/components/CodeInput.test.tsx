import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { CodeInput } from './CodeInput';

function Example({ onValue }: { onValue: (value: string) => void }) {
  const [value, setValue] = useState('');
  return (
    <CodeInput
      label="Code"
      digitLabel={(index) => `Digit ${index}`}
      value={value}
      onChange={(next) => {
        setValue(next);
        onValue(next);
      }}
    />
  );
}

afterEach(cleanup);

describe('CodeInput', () => {
  const box = (index: number) => screen.getByRole('textbox', { name: `Digit ${index}` });

  it('moves on after each digit and goes back on erase', async () => {
    const onValue = vi.fn();
    render(<Example onValue={onValue} />);
    await userEvent.click(box(1));
    await userEvent.keyboard('48x2');
    expect(onValue).toHaveBeenLastCalledWith('482');
    expect(document.activeElement).toBe(box(4));
    await userEvent.keyboard('{Backspace}');
    expect(onValue).toHaveBeenLastCalledWith('48');
    expect(document.activeElement).toBe(box(3));
  });

  it('spreads a pasted code and replaces a digit', async () => {
    const onValue = vi.fn();
    render(<Example onValue={onValue} />);
    await userEvent.click(box(1));
    await userEvent.paste('123 456');
    expect(onValue).toHaveBeenLastCalledWith('123456');
    await userEvent.click(box(2));
    await userEvent.keyboard('9');
    expect(onValue).toHaveBeenLastCalledWith('193456');
  });

  it('takes a new code typed over a full one, even with the same digits', async () => {
    const onValue = vi.fn();
    render(<Example onValue={onValue} />);
    await userEvent.click(box(1));
    await userEvent.keyboard('111111');
    await userEvent.click(box(1));
    await userEvent.keyboard('123456');
    expect(onValue).toHaveBeenLastCalledWith('123456');
  });

  it('replaces from the first box when a whole code is pasted in any box', async () => {
    const onValue = vi.fn();
    render(<Example onValue={onValue} />);
    await userEvent.click(box(1));
    await userEvent.paste('111111');
    await userEvent.click(box(4));
    await userEvent.paste('987654');
    expect(onValue).toHaveBeenLastCalledWith('987654');
  });
});

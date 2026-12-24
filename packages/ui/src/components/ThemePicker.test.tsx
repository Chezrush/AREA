import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ThemePicker } from './ThemePicker';

afterEach(cleanup);

describe('ThemePicker', () => {
  it('names the three choices and reports the one picked', async () => {
    const onChange = vi.fn();
    render(
      <ThemePicker
        label="Theme"
        labels={{ system: 'System', light: 'Light', dark: 'Dark' }}
        value="system"
        onChange={onChange}
      />,
    );
    expect(screen.getByRole('radiogroup', { name: 'Theme' })).toBeDefined();
    expect(screen.getByRole<HTMLInputElement>('radio', { name: 'System' }).checked).toBe(true);
    await userEvent.click(screen.getByRole('radio', { name: 'Dark' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('dark');
  });
});

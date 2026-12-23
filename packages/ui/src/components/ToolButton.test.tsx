import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Trash2 } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ToolButton } from './ToolButton';

afterEach(cleanup);

describe('ToolButton', () => {
  it('takes its name from aria-label when it is an icon alone', async () => {
    const onPress = vi.fn();
    render(<ToolButton icon={Trash2} aria-label="Delete" onPress={onPress} />);
    await userEvent.click(screen.getByRole('button', { name: 'Delete' }));
    expect(onPress).toHaveBeenCalledOnce();
  });

  it('shows a label and can be disabled', () => {
    render(<ToolButton icon={Trash2} label="Delete" isDisabled />);
    expect(screen.getByRole('button', { name: 'Delete' }).hasAttribute('disabled')).toBe(true);
  });
});

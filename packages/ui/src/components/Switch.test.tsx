import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Switch } from './Switch';

afterEach(cleanup);

describe('Switch', () => {
  it('is named even when the label is not shown', async () => {
    const onChange = vi.fn();
    render(<Switch label="Enable digest" onChange={onChange} />);
    await userEvent.click(screen.getByRole('switch', { name: 'Enable digest' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });

  it('shows its label first as a setting', () => {
    render(<Switch label="Active" isLabelFirst />);
    expect(screen.getByText('Active').className).not.toContain('sr-only');
    expect(screen.getByRole('switch', { name: 'Active' })).toBeDefined();
  });
});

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

  it('can be a link that opens elsewhere', () => {
    render(<ToolButton icon={Trash2} aria-label="Open in a new tab" href="/areas/1" isNewTab />);
    const link = screen.getByRole('link', { name: 'Open in a new tab' });
    expect(link.getAttribute('href')).toBe('/areas/1');
    expect(link.getAttribute('target')).toBe('_blank');
  });

  it('reads the context after the label', () => {
    render(<ToolButton icon={Trash2} label="Remove" context="Hugo" />);
    expect(screen.getByRole('button', { name: 'Remove Hugo' })).toBeDefined();
  });

  it('keeps the id it is given', () => {
    render(<ToolButton icon={Trash2} aria-label="Delete" id="delete-1" />);
    expect(screen.getByRole('button', { name: 'Delete' }).id).toBe('delete-1');
  });
});

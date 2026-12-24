import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Trash2 } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Dialog } from './Dialog';

afterEach(cleanup);

describe('Dialog', () => {
  it('is named by its title and closes on Escape', async () => {
    const onOpenChange = vi.fn();
    render(<Dialog isOpen onOpenChange={onOpenChange} title="Delete?" actions={null} />);
    expect(screen.getByRole('dialog', { name: 'Delete?' })).toBeDefined();
    await userEvent.keyboard('{Escape}');
    expect(onOpenChange).toHaveBeenCalledExactlyOnceWith(false);
  });

  it('draws its icon in a drop, hidden from assistive technologies', () => {
    render(<Dialog isOpen onOpenChange={() => {}} title="Delete?" actions={null} icon={Trash2} />);
    const drawing = screen.getByRole('dialog').querySelector('svg');
    expect(drawing?.closest('[aria-hidden="true"]')).not.toBeNull();
  });

  it('is an alert dialog for a danger', () => {
    render(<Dialog isOpen onOpenChange={() => {}} title="Delete?" actions={null} isDanger />);
    expect(screen.getByRole('alertdialog', { name: 'Delete?' })).toBeDefined();
  });
});

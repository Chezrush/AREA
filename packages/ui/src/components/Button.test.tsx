import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Plus } from 'lucide-react';
import type { FormEvent } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Button } from './Button';

afterEach(cleanup);

describe('Button', () => {
  it('runs its action on press', async () => {
    const onPress = vi.fn();
    render(<Button label="Save" icon={Plus} onPress={onPress} />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onPress).toHaveBeenCalledOnce();
  });

  it('ignores presses while disabled or pending', async () => {
    const onPress = vi.fn();
    render(
      <>
        <Button label="Off" isDisabled onPress={onPress} />
        <Button label="Busy" isPending pendingLabel="Saving" onPress={onPress} />
      </>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Off' }));
    await userEvent.click(screen.getByRole('button', { name: /Busy/ }));
    expect(onPress).not.toHaveBeenCalled();
    expect(screen.getByRole('progressbar', { name: 'Saving' })).toBeDefined();
  });

  it('is a link when it has an address', () => {
    render(<Button label="New AREA" href="/areas/new" />);
    expect(screen.getByRole('link', { name: 'New AREA' }).getAttribute('href')).toBe('/areas/new');
  });

  it('can take the whole width', () => {
    render(<Button label="Sign in" isFullWidth />);
    expect(screen.getByRole('button', { name: 'Sign in' }).className).toContain('w-full');
  });

  it('has a dark variant for a button on a syrup', () => {
    render(<Button variant="cassis" label="Reconnect" />);
    expect(screen.getByRole('button').className).toContain('bg-cassis');
  });

  it('has a variant without a ground for a secondary action', () => {
    render(<Button variant="quiet" label="Disconnect" />);
    expect(screen.getByRole('button').className).toContain('bg-transparent');
  });

  it('can be read with a longer name than its label', () => {
    render(
      <>
        <Button label="Add" aria-label="Add a step after the trigger" />
        <Button label="History" aria-label="History of Digest" href="/runs" />
      </>,
    );
    expect(screen.getByRole('button', { name: 'Add a step after the trigger' })).toBeDefined();
    expect(screen.getByRole('link', { name: 'History of Digest' })).toBeDefined();
  });

  it('keeps the focus and does not send its form again while pending', async () => {
    const onSubmit = vi.fn((event: FormEvent) => event.preventDefault());
    const form = (isPending: boolean) => (
      <form onSubmit={onSubmit}>
        <Button type="submit" label="Send" isPending={isPending} pendingLabel="Sending" />
      </form>
    );
    const { rerender } = render(form(false));
    const button = screen.getByRole('button', { name: 'Send' });
    await userEvent.click(button);
    rerender(form(true));
    await userEvent.click(button);
    expect(onSubmit).toHaveBeenCalledOnce();
    expect(document.activeElement).toBe(button);
  });
});

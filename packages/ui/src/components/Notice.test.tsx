import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Notice } from './Notice';

afterEach(cleanup);

describe('Notice', () => {
  it('interrupts only for a danger', () => {
    render(
      <>
        <Notice title="Saved" />
        <Notice title="Service down" kind="danger" />
      </>,
    );
    expect(screen.getByRole('status').textContent).toBe('Saved');
    expect(screen.getByRole('alert').textContent).toBe('Service down');
  });

  it('is dismissed through a named button', async () => {
    const onDismiss = vi.fn();
    render(<Notice title="Saved" onDismiss={onDismiss} dismissLabel="Close" />);
    await userEvent.click(screen.getByRole('button', { name: 'Close' }));
    expect(onDismiss).toHaveBeenCalledOnce();
  });

  it('can have no glyph', () => {
    const { container } = render(<Notice title="Note" kind="plain" />);
    expect(container.querySelector('svg')).toBeNull();
  });
});

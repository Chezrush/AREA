import { act, cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { CopyField } from './CopyField';

afterEach(cleanup);

describe('CopyField', () => {
  it('copies the value and says so', async () => {
    const user = userEvent.setup();
    render(<CopyField label="Link" value="area.example/a" copyLabel="Copy" copiedLabel="Copied" />);
    await user.click(screen.getByRole('button', { name: 'Copy' }));
    expect(await navigator.clipboard.readText()).toBe('area.example/a');
    expect(screen.getByRole('button', { name: 'Copied' })).toBeDefined();
  });

  it('keeps its label when the clipboard refuses', async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('denied'));
    render(<CopyField label="Link" value="area.example/a" copyLabel="Copy" copiedLabel="Copied" />);
    await user.click(screen.getByRole('button', { name: 'Copy' }));
    expect(screen.getByRole('button', { name: 'Copy' })).toBeDefined();
  });

  it('does nothing without a clipboard', async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator, 'clipboard', 'get').mockReturnValue(undefined as unknown as Clipboard);
    render(<CopyField label="Link" value="area.example/a" copyLabel="Copy" copiedLabel="Copied" />);
    await user.click(screen.getByRole('button', { name: 'Copy' }));
    expect(screen.getByRole('button', { name: 'Copy' })).toBeDefined();
    vi.restoreAllMocks();
  });

  it('offers to copy again after a moment', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(<CopyField label="Link" value="area.example/a" copyLabel="Copy" copiedLabel="Copied" />);
    await user.click(screen.getByRole('button', { name: 'Copy' }));
    await act(() => vi.advanceTimersByTimeAsync(2000));
    expect(screen.getByRole('button', { name: 'Copy' })).toBeDefined();
    vi.useRealTimers();
  });
});

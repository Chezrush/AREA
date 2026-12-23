import { act, cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createToasts, ToastRegion } from './Toast';

afterEach(cleanup);

describe('Toast', () => {
  it('shows a message and runs its action', async () => {
    const toasts = createToasts();
    const onPress = vi.fn();
    render(<ToastRegion toasts={toasts} label="Notifications" closeLabel="Close" />);
    act(() => toasts.show({ message: 'Deleted', action: { label: 'Undo', onPress } }));
    await userEvent.click(await screen.findByRole('button', { name: 'Undo' }));
    expect(onPress).toHaveBeenCalledOnce();
    expect(screen.queryByText('Deleted')).toBeNull();
  });
});

import { describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import { ToastRegion } from './Toast';
import { createToasts } from './toasts';

describe('Toast', () => {
  it('leaves after 5 seconds, unless it has an action', async () => {
    jest.useFakeTimers();
    const toasts = createToasts();
    await render(<ToastRegion toasts={toasts} label="Messages" closeLabel="Close" />);
    await act(() => {
      toasts.show({ message: 'Saved' });
      toasts.show({ message: 'Deleted', action: { label: 'Undo', onPress: () => {} } });
    });
    expect(screen.getByText('Saved')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTime(5000));
    expect(screen.queryByText('Saved')).toBeNull();
    expect(screen.getByText('Deleted')).toBeOnTheScreen();
    jest.useRealTimers();
  });

  it('runs its action and closes', async () => {
    const onPress = jest.fn();
    const toasts = createToasts();
    await render(<ToastRegion toasts={toasts} label="Messages" closeLabel="Close" />);
    await act(() => toasts.show({ message: 'Deleted', action: { label: 'Undo', onPress } }));
    await fireEvent.press(screen.getByRole('button', { name: 'Undo' }));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(screen.queryByText('Deleted')).toBeNull();
  });

  it('shows at most three at once', async () => {
    const toasts = createToasts();
    await render(<ToastRegion toasts={toasts} label="Messages" closeLabel="Close" />);
    await act(() => {
      for (const message of ['1', '2', '3', '4']) {
        toasts.show({ message, action: { label: 'Ok', onPress: () => {} } });
      }
    });
    expect(screen.queryByText('4')).toBeNull();
    await fireEvent.press(screen.getAllByRole('button', { name: 'Close' })[0] as never);
    expect(screen.getByText('4')).toBeOnTheScreen();
  });
});

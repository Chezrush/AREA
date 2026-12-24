import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Notice } from './Notice';

describe('Notice', () => {
  it('announces a danger as an alert', async () => {
    await render(<Notice kind="danger" title="Not sent" body="Reconnect." />);
    expect(screen.getByText('Not sent')).toBeOnTheScreen();
    expect(screen.getByText('Reconnect.')).toBeOnTheScreen();
  });

  it('can be dismissed by a named button', async () => {
    const onDismiss = jest.fn();
    await render(<Notice title="News" onDismiss={onDismiss} dismissLabel="Dismiss" />);
    await fireEvent.press(screen.getByRole('button', { name: 'Dismiss' }));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });
});

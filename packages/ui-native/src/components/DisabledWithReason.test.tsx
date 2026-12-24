import { describe, expect, it } from '@jest/globals';
import { render, screen } from '@testing-library/react-native';
import { Pressable } from 'react-native';
import { DisabledWithReason } from './DisabledWithReason';

describe('DisabledWithReason', () => {
  it('writes the reason and gives it to the control', async () => {
    await render(
      <DisabledWithReason reason="Reconnect Twitch.">
        {(reason) => <Pressable testID="control" accessibilityHint={reason} />}
      </DisabledWithReason>,
    );
    expect(screen.getByText('Reconnect Twitch.')).toBeOnTheScreen();
    expect(screen.getByTestId('control').props.accessibilityHint).toBe('Reconnect Twitch.');
  });
});

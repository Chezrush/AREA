import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { ServiceRow } from './ServiceRow';

describe('ServiceRow', () => {
  it('presses the row and keeps the trailing control apart', async () => {
    const onPress = jest.fn();
    await render(
      <ServiceRow
        mark={null}
        name="GitHub"
        detail="2 AREAs"
        onPress={onPress}
        trailing={<Text>Connected</Text>}
      />,
    );
    await fireEvent.press(screen.getByRole('button'));
    expect(onPress).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Connected')).toBeOnTheScreen();
  });

  it('ignores presses when disabled', async () => {
    const onPress = jest.fn();
    await render(<ServiceRow mark={null} name="Spotify" onPress={onPress} isDisabled />);
    expect(screen.getByRole('button')).toBeDisabled();
    await fireEvent.press(screen.getByRole('button'));
    expect(onPress).not.toHaveBeenCalled();
  });
});

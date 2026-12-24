import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { Card } from './Card';

describe('Card', () => {
  it('shows its content without being a control', async () => {
    await render(
      <Card>
        <Text>Inside</Text>
      </Card>,
    );
    expect(screen.getByText('Inside')).toBeOnTheScreen();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('is one named button when pressable', async () => {
    const onPress = jest.fn();
    await render(
      <Card variant="curacao" onPress={onPress} accessibilityLabel="Open">
        <Text>Inside</Text>
      </Card>,
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Open' }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('takes smaller corners inside another card', async () => {
    await render(
      <Card isNested>
        <Text>{'Inner'}</Text>
      </Card>,
    );
    expect(screen.root).toHaveStyle({ borderRadius: 20 });
  });
});

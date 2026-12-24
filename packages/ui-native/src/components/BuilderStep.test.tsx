import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { BuilderStep } from './BuilderStep';

describe('BuilderStep', () => {
  it('reads its title, subtitle and error', async () => {
    await render(
      <BuilderStep mark={null} title="Send a mail" subtitle="Gmail" error="Reconnect Gmail" />,
    );
    expect(screen.getByText('Send a mail')).toBeOnTheScreen();
    expect(screen.getByText('Gmail')).toBeOnTheScreen();
    expect(screen.getByText('Reconnect Gmail')).toBeOnTheScreen();
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('opens when it can, and hints at the error', async () => {
    const onPress = jest.fn();
    await render(<BuilderStep mark={null} title="Send" error="Broken" onPress={onPress} />);
    const button = screen.getByRole('button');
    expect(button.props.accessibilityHint).toBe('Broken');
    await fireEvent.press(button);
    expect(onPress).toHaveBeenCalled();
  });
});

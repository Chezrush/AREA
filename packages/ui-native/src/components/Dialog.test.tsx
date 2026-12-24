import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Text } from 'react-native';
import { Dialog } from './Dialog';
import { DialogButton } from './DialogButton';

describe('Dialog', () => {
  it('shows its title and answers', async () => {
    const onPress = jest.fn();
    await render(
      <Dialog
        isOpen
        onOpenChange={() => {}}
        title="Sign out?"
        actions={<DialogButton label="Yes" onPress={onPress} isStrong />}
      >
        <Text>Body</Text>
      </Dialog>,
    );
    expect(screen.getByRole('header', { name: 'Sign out?' })).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Yes' }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it('closes on a press outside', async () => {
    const onOpenChange = jest.fn();
    await render(<Dialog isOpen onOpenChange={onOpenChange} title="Question" actions={null} />);
    await fireEvent.press(screen.getByTestId('scrim', { includeHiddenElements: true }));
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it('is not closed outside when the choice cannot be undone', async () => {
    const onOpenChange = jest.fn();
    await render(
      <Dialog isOpen isDanger onOpenChange={onOpenChange} title="Delete?" actions={null} />,
    );
    await fireEvent.press(screen.getByTestId('scrim', { includeHiddenElements: true }));
    expect(onOpenChange).not.toHaveBeenCalled();
  });
});

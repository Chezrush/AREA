import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Pencil } from 'lucide-react-native';
import { ToolButton } from './ToolButton';

describe('ToolButton', () => {
  it('is named by its aria-label when it shows an icon alone', async () => {
    const onPress = jest.fn();
    await render(<ToolButton icon={Pencil} aria-label="Rename" onPress={onPress} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Rename' }));
    expect(onPress).toHaveBeenCalled();
  });

  it('says that it is disabled', async () => {
    await render(<ToolButton icon={Pencil} label="Rename" isDisabled />);
    expect(screen.getByRole('button', { name: 'Rename' })).toBeDisabled();
  });
});

import { describe, expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Pressable, Text } from 'react-native';
import { Menu } from './Menu';

describe('Menu', () => {
  const items = [
    { id: 'light', label: 'Light', isSelected: true },
    { id: 'dark', label: 'Dark', isSelected: false },
  ];
  const trigger = (
    <Pressable accessibilityRole="button" accessibilityLabel="Theme">
      <Text>Theme</Text>
    </Pressable>
  );

  it('opens from its trigger and reports the command', async () => {
    const onAction = jest.fn();
    await render(<Menu trigger={trigger} items={items} onAction={onAction} />);
    expect(screen.queryByRole('menuitem')).toBeNull();
    await fireEvent.press(screen.getByRole('button', { name: 'Theme' }));
    expect(screen.getByRole('menuitem', { name: 'Light' })).toBeSelected();
    await fireEvent.press(screen.getByRole('menuitem', { name: 'Dark' }));
    expect(onAction).toHaveBeenCalledWith('dark');
    expect(screen.queryByRole('menuitem')).toBeNull();
  });

  it('closes when the press is outside', async () => {
    const onAction = jest.fn();
    await render(<Menu trigger={trigger} items={items} onAction={onAction} />);
    await fireEvent.press(screen.getByRole('button', { name: 'Theme' }));
    await fireEvent.press(screen.getByTestId('scrim', { includeHiddenElements: true }));
    expect(screen.queryByRole('menuitem')).toBeNull();
    expect(onAction).not.toHaveBeenCalled();
  });

  it('can start open, once its trigger is laid out', async () => {
    await render(<Menu trigger={trigger} items={items} onAction={jest.fn()} defaultOpen />);
    await fireEvent(screen.getByTestId('menu-anchor'), 'layout');
    expect(screen.getByRole('menuitem', { name: 'Light' })).toBeSelected();
  });
});

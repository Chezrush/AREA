import { expect, it, jest } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { Pressable, StyleSheet } from 'react-native';
import { Menu } from './Menu';

// Like iOS, which still draws what a Modal holds for a moment after it closes.
jest.mock('react-native/Libraries/Modal/Modal', () => ({
  __esModule: true,
  default: ({ children }: { children: React.ReactNode }) => children,
}));

it('stays at its place while it closes', async () => {
  await render(
    <Menu
      trigger={<Pressable accessibilityRole="button" accessibilityLabel="Theme" />}
      items={[{ id: 'light', label: 'Light' }]}
      onAction={jest.fn()}
    />,
  );
  const place = () => {
    const { top, right } = StyleSheet.flatten(
      screen.getByTestId('menu', { includeHiddenElements: true }).props.style,
    );
    return { top, right };
  };
  await fireEvent.press(screen.getByLabelText('Theme', { includeHiddenElements: true }));
  const open = place();
  expect(open.top).toBeGreaterThan(0);

  await fireEvent.press(screen.getByTestId('scrim', { includeHiddenElements: true }));
  expect(place()).toEqual(open);
});

import { describe, expect, it } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { StyleSheet } from 'react-native';
import { ScreenTitle } from './ScreenTitle';

const words = 'All good';
const long = 'Browse';

describe('ScreenTitle', () => {
  it('is a heading', async () => {
    await render(<ScreenTitle size="xl">{words}</ScreenTitle>);
    expect(screen.getByRole('header', { name: words })).toBeOnTheScreen();
  });

  it('shrinks to the room it is given, not to the window', async () => {
    await render(<ScreenTitle size="xl">{long}</ScreenTitle>);
    const size = () => StyleSheet.flatten(screen.getByRole('header').props.style).fontSize;
    const before = size() ?? 0;
    await fireEvent(screen.getByTestId('screen-title'), 'layout', {
      nativeEvent: { layout: { width: 200, height: 100 } },
    });
    expect(size()).toBeLessThan(before);
  });
});

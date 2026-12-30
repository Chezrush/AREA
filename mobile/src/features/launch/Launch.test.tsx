import { afterEach, beforeEach, describe, expect, it, jest } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react-native';
import * as SecureStore from 'expo-secure-store';
import * as SplashScreen from 'expo-splash-screen';
import { AccessibilityInfo, Text } from 'react-native';

import { Launch } from './Launch';

jest.mock('expo-secure-store', () => ({ getItemAsync: jest.fn(), setItemAsync: jest.fn() }));
jest.mock('expo-splash-screen', () => ({
  preventAutoHideAsync: jest.fn(),
  setOptions: jest.fn(),
  hide: jest.fn(),
}));

const saved = jest.mocked(SecureStore.getItemAsync);
const save = jest.mocked(SecureStore.setItemAsync);
const reduceMotion = jest.spyOn(AccessibilityInfo, 'isReduceMotionEnabled');

const app = (isReady: boolean) => (
  <Launch isReady={isReady}>
    <Text>My workflows</Text>
  </Launch>
);
const opening = () => screen.queryByRole('image', { name: 'AREA' });
/** Advances frame by frame, so that what a timer starts runs in its turn. */
async function wait(ms: number) {
  for (let passed = 0; passed <= ms; passed += 50) {
    await act(async () => jest.advanceTimersByTime(passed === 0 ? 0 : 50));
  }
}

describe('Launch', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    saved.mockReset().mockResolvedValue(null);
    save.mockReset().mockResolvedValue(undefined);
    reduceMotion.mockResolvedValue(false);
  });
  afterEach(() => {
    jest.useRealTimers();
  });

  it('plays the long opening at first launch, for less than 3 s, and remembers it', async () => {
    await render(app(true));
    await wait(0);
    expect(opening()).toBeOnTheScreen();
    expect(save).toHaveBeenCalledWith('area.opened', 'yes');
    // Under the opening, the app is not read by a screen reader.
    expect(screen.queryByText('My workflows', { includeHiddenElements: false })).toBeNull();

    await wait(2700);
    expect(opening()).toBeOnTheScreen();
    await wait(300);
    expect(opening()).toBeNull();
    expect(screen.getByText('My workflows', { includeHiddenElements: false })).toBeOnTheScreen();
  });

  it('replaces the launch screen of the system once it is drawn', async () => {
    await render(app(true));
    await wait(0);
    expect(SplashScreen.hide).not.toHaveBeenCalled();

    await fireEvent(screen.getByTestId('opening'), 'layout');
    expect(SplashScreen.hide).toHaveBeenCalledTimes(1);
  });

  it('does not wait for the phone to remember the launch', async () => {
    save.mockReturnValue(new Promise(() => {}));
    await render(app(true));
    await wait(0);
    expect(opening()).toBeOnTheScreen();
  });

  it.each([
    ['the app was opened before', () => saved.mockResolvedValue('yes')],
    ['the store cannot be read', () => saved.mockRejectedValue(new Error('locked'))],
  ])('is short when %s', async (_, given) => {
    given();
    await render(app(true));
    await wait(0);
    expect(opening()).toBeOnTheScreen();
    await wait(1100);
    expect(opening()).toBeNull();
  });

  it('shows the whole word at once, still, when motion is reduced', async () => {
    reduceMotion.mockResolvedValue(true);
    await render(app(true));
    await wait(0);
    const word = JSON.stringify(screen.toJSON());
    expect(screen.getAllByTestId('stroke', { includeHiddenElements: true })).toHaveLength(9);

    await wait(1000);
    expect(JSON.stringify(screen.toJSON())).toBe(word);
    await wait(300);
    expect(opening()).toBeNull();
  });

  it('stays until the app is ready', async () => {
    saved.mockResolvedValue('yes');
    await render(app(false));
    await wait(0);
    await wait(5000);
    expect(opening()).toBeOnTheScreen();

    await screen.rerender(app(true));
    await wait(300);
    expect(opening()).toBeNull();
  });
});

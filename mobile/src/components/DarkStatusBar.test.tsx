import { beforeEach, expect, it, jest } from '@jest/globals';
import { render } from '@testing-library/react-native';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { Platform } from 'react-native';

import { DarkStatusBar } from './DarkStatusBar';

jest.mock('expo-router', () => ({ Stack: { Screen: jest.fn(() => null) } }));
jest.mock('expo-status-bar', () => ({ StatusBar: jest.fn(() => null) }));

const screenOptions = jest.mocked(Stack.Screen as unknown as jest.Mock);
const component = jest.mocked(StatusBar as unknown as jest.Mock);

beforeEach(() => {
  screenOptions.mockClear();
  component.mockClear();
});

it('uses the option of the screen on iOS', async () => {
  jest.replaceProperty(Platform, 'OS', 'ios');
  await render(<DarkStatusBar />);
  expect(screenOptions.mock.calls[0]?.[0]).toEqual({ options: { statusBarStyle: 'dark' } });
  expect(component).not.toHaveBeenCalled();
});

it('leaves the screen alone on Android, where two writers would compete', async () => {
  jest.replaceProperty(Platform, 'OS', 'android');
  await render(<DarkStatusBar />);
  expect(component.mock.calls[0]?.[0]).toMatchObject({ style: 'dark' });
  expect(screenOptions).not.toHaveBeenCalled();
});

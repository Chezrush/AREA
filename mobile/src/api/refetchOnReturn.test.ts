import { expect, it, jest } from '@jest/globals';
import { focusManager } from '@tanstack/react-query';
import { AppState, type AppStateStatus } from 'react-native';

import { refetchOnReturn } from './refetchOnReturn';

it('tells the data client when the app leaves the screen and comes back', () => {
  let change: ((state: AppStateStatus) => void) | undefined;
  const remove = jest.fn();
  jest.spyOn(AppState, 'addEventListener').mockImplementation((_type, listener) => {
    change = listener;
    return { remove };
  });
  const stop = refetchOnReturn();

  change?.('background');
  expect(focusManager.isFocused()).toBe(false);
  change?.('active');
  expect(focusManager.isFocused()).toBe(true);

  stop();
  expect(remove).toHaveBeenCalled();
});

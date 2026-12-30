import { focusManager } from '@tanstack/react-query';
import { AppState } from 'react-native';

/** Reads the data on screen again when the user comes back to the app, such as from the web. */
export function refetchOnReturn() {
  const subscription = AppState.addEventListener('change', (state) =>
    focusManager.setFocused(state === 'active'),
  );
  return () => subscription.remove();
}

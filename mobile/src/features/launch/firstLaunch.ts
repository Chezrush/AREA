import * as SecureStore from 'expo-secure-store';

// Not a secret: the same storage as the server address, so that the app needs only one.
const KEY = 'area.opened';

/** Whether the app was opened before on this phone. Remembers this launch for the next ones. */
export async function wasOpenedBefore(): Promise<boolean> {
  if ((await SecureStore.getItemAsync(KEY)) !== null) return true;
  // Not awaited: the opening must not wait for a write, and without it is only long once more.
  void SecureStore.setItemAsync(KEY, 'yes').catch(() => undefined);
  return false;
}

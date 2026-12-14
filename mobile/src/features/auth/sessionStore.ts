import * as SecureStore from 'expo-secure-store';

// The session token is a secret: it lives in the Android Keystore through expo-secure-store only.
const KEY = 'area.session';

/** Reads the saved session token, or `null` when signed out. */
export function loadSessionToken(): Promise<string | null> {
  return SecureStore.getItemAsync(KEY);
}

/** Saves the session token returned by the login. */
export function saveSessionToken(token: string): Promise<void> {
  return SecureStore.setItemAsync(KEY, token);
}

/** Deletes the session token. */
export function clearSessionToken(): Promise<void> {
  return SecureStore.deleteItemAsync(KEY);
}

import * as SecureStore from 'expo-secure-store';

// The address is not a secret, but secure storage is already needed for the session token (MOB-3):
// one storage module instead of two.
const KEY = 'area.serverAddress';

/** Reads the saved server address, or `null` on first launch. */
export function loadServerAddress(): Promise<string | null> {
  return SecureStore.getItemAsync(KEY);
}

/** Saves the server address, already checked and normalised. */
export function saveServerAddress(address: string): Promise<void> {
  return SecureStore.setItemAsync(KEY, address);
}

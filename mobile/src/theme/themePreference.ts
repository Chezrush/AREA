import * as SecureStore from 'expo-secure-store';
import { Appearance } from 'react-native';

/** The themes a person can choose; `system` follows the phone. */
export const themePreferences = ['system', 'light', 'dark'] as const;

/** One of {@link themePreferences}. */
export type ThemePreference = (typeof themePreferences)[number];

// Not a secret: the same storage as the server address, so that the app needs only one.
const KEY = 'area.theme';

/** Reads the saved choice. `system` when there is none, or one this version does not know. */
export async function loadThemePreference(): Promise<ThemePreference> {
  const saved = await SecureStore.getItemAsync(KEY);
  return themePreferences.find((preference) => preference === saved) ?? 'system';
}

/** Saves the choice for the next launches. */
export function saveThemePreference(preference: ThemePreference): Promise<void> {
  return SecureStore.setItemAsync(KEY, preference);
}

/**
 * Applies the choice to the whole app: the components of AREA UI, the status bar, and what the
 * system draws, such as the keyboard.
 */
export function applyThemePreference(preference: ThemePreference): void {
  Appearance.setColorScheme(preference === 'system' ? 'unspecified' : preference);
}

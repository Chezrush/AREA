import * as SecureStore from 'expo-secure-store';

import { detectLanguage, followDeviceLanguage, i18n, supportedLanguages } from './index';

/** The languages a person can choose; `system` follows the phone. */
export const languagePreferences = ['system', ...supportedLanguages] as const;

/** One of {@link languagePreferences}. */
export type LanguagePreference = (typeof languagePreferences)[number];

// Not a secret: the same storage as the server address, so that the app needs only one.
const KEY = 'area.language';

let current: LanguagePreference = 'system';
let stopFollowing: (() => void) | undefined;

/** The choice in use. */
export const languagePreference = () => current;

async function apply(preference: LanguagePreference) {
  current = preference;
  stopFollowing?.();
  stopFollowing = preference === 'system' ? followDeviceLanguage() : undefined;
  await i18n.changeLanguage(preference === 'system' ? detectLanguage() : preference);
}

/** Applies the saved choice at start up. An unreadable store is treated like a first launch. */
export async function restoreLanguage(): Promise<void> {
  const saved = await SecureStore.getItemAsync(KEY).catch(() => null);
  await apply(languagePreferences.find((preference) => preference === saved) ?? 'system');
}

/** Changes the language at once, and keeps the choice for the next launches. */
export async function chooseLanguage(preference: LanguagePreference): Promise<void> {
  await apply(preference);
  // Not saved, the choice still lasts until the app is closed.
  await SecureStore.setItemAsync(KEY, preference).catch(() => undefined);
}

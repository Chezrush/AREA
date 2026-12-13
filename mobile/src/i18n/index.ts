import { getLocales } from 'expo-localization';
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';

import en from './en.json';
import fr from './fr.json';

/** Languages the app is translated into; English is the fallback. */
export const supportedLanguages = ['en', 'fr'] as const;

/** One of the languages in {@link supportedLanguages}. */
export type SupportedLanguage = (typeof supportedLanguages)[number];

/** Returns the first device language the app supports, or English. */
export function detectLanguage(): SupportedLanguage {
  for (const locale of getLocales()) {
    const match = supportedLanguages.find((language) => language === locale.languageCode);
    if (match) {
      return match;
    }
  }
  return 'en';
}

// Initialised at import time so that every screen can call useTranslation on its first render.
void i18n.use(initReactI18next).init({
  resources: {
    en: { translation: en },
    fr: { translation: fr },
  },
  lng: detectLanguage(),
  fallbackLng: 'en',
  // React already escapes rendered text.
  interpolation: { escapeValue: false },
});

export { i18n };

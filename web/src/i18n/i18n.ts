import i18next from 'i18next';
import { initReactI18next } from 'react-i18next';
import en from './en.json';
import fr from './fr.json';

/** Languages the interface is translated into, the fallback first. */
export const SUPPORTED_LANGUAGES = ['en', 'fr'] as const;

/** A language the interface is translated into. */
export type Language = (typeof SUPPORTED_LANGUAGES)[number];

/** Language used when neither the saved choice nor the browser gives a supported one. */
export const FALLBACK_LANGUAGE: Language = 'en';

const STORAGE_KEY = 'lang';

function isSupported(value: string | null | undefined): value is Language {
  return SUPPORTED_LANGUAGES.some((language) => language === value);
}

/**
 * Picks the interface language: the user's saved choice, then the first supported browser
 * language, then English.
 *
 * @param saved - Language saved by the language picker, if any.
 * @param browserLanguages - The browser's preferred languages, most preferred first (`fr-FR`).
 */
export function pickLanguage(saved: string | null, browserLanguages: readonly string[]): Language {
  if (isSupported(saved)) return saved;
  const browser = browserLanguages.map((tag) => tag.split('-')[0]).find(isSupported);
  return browser ?? FALLBACK_LANGUAGE;
}

function readSavedLanguage(): string | null {
  try {
    return localStorage.getItem(STORAGE_KEY);
  } catch {
    // Storage can be blocked (private browsing, cookies disabled): behave as if nothing was saved.
    return null;
  }
}

/** The i18next instance of the web client, initialised on import. */
export const i18n = i18next.createInstance();

void i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, fr: { translation: fr } },
  lng: pickLanguage(readSavedLanguage(), navigator.languages),
  fallbackLng: FALLBACK_LANGUAGE,
  supportedLngs: SUPPORTED_LANGUAGES,
  interpolation: { escapeValue: false }, // React already escapes rendered text.
});

function applyLanguage(language: string): void {
  // Screen readers pick their voice from the page language (WCAG 3.1.1).
  document.documentElement.lang = language;
}

i18n.on('languageChanged', (language) => {
  applyLanguage(language);
  try {
    localStorage.setItem(STORAGE_KEY, language);
  } catch {
    // Storage blocked: the choice only lasts until the page is reloaded.
  }
});
applyLanguage(i18n.language);

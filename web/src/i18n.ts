import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import en from './locales/en.json';
import fr from './locales/fr.json';

export const SUPPORTED_LANGUAGES = ['fr', 'en'] as const;
export type Language = (typeof SUPPORTED_LANGUAGES)[number];

const STORAGE_KEY = 'lang';
const DEFAULT_LANGUAGE: Language = 'fr';

function isSupported(value: string | null | undefined): value is Language {
  return SUPPORTED_LANGUAGES.includes(value as Language);
}

// Order: the user's saved choice, then the browser language, then French.
function initialLanguage(): Language {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (isSupported(saved)) return saved;
  } catch {
    // Storage unavailable (private browsing, blocked cookies): fall through.
  }
  const browser = navigator.language.split('-')[0];
  return isSupported(browser) ? browser : DEFAULT_LANGUAGE;
}

void i18n.use(initReactI18next).init({
  resources: { fr: { translation: fr }, en: { translation: en } },
  lng: initialLanguage(),
  fallbackLng: DEFAULT_LANGUAGE,
  interpolation: { escapeValue: false }, // React already escapes rendered text.
});

function applyLanguage(lng: string): void {
  document.documentElement.lang = lng;
}

i18n.on('languageChanged', (lng) => {
  applyLanguage(lng);
  try {
    localStorage.setItem(STORAGE_KEY, lng);
  } catch {
    // Storage unavailable: the choice only lasts for this page load.
  }
});
applyLanguage(i18n.language);

export default i18n;

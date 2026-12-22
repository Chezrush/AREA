import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import fr from './locales/fr.json';
import en from './locales/en.json';

const saved = (() => { try { return localStorage.getItem('lang'); } catch { return null; } })();

void i18n.use(initReactI18next).init({
  resources: { fr: { translation: fr }, en: { translation: en } },
  lng: saved ?? 'fr',
  fallbackLng: 'fr',
  interpolation: { escapeValue: false }, // React échappe déjà le texte rendu
});

i18n.on('languageChanged', (lng) => {
  document.documentElement.lang = lng;
  try { localStorage.setItem('lang', lng); } catch { /* stockage indisponible */ }
});
document.documentElement.lang = i18n.language;

export default i18n;

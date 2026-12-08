import 'i18next';
import type fr from './locales/fr.json';

// Types translation keys from the French file: t('unknown.key') fails to compile.
declare module 'i18next' {
  interface CustomTypeOptions {
    defaultNS: 'translation';
    resources: { translation: typeof fr };
  }
}

import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { FALLBACK_LANGUAGE, SUPPORTED_LANGUAGES } from '@/i18n/i18n';

/** Gives a function that picks, in a text of the catalogue, the language of the interface. */
export function useLocalizedText() {
  const { i18n } = useTranslation();
  const language =
    SUPPORTED_LANGUAGES.find((supported) => supported === i18n.resolvedLanguage) ??
    FALLBACK_LANGUAGE;
  return (text: Schema<'LocalizedText'>) => text[language];
}

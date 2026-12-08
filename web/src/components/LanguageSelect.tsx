import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import { SUPPORTED_LANGUAGES, type Language } from '../i18n';

// Each language is named in itself, so a user can find theirs whatever the current language.
const NATIVE_NAMES: Record<Language, string> = {
  fr: 'Français',
  en: 'English',
};

export default function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const id = useId();

  return (
    <div>
      <label htmlFor={id}>{t('language.label')}</label>{' '}
      <select
        id={id}
        value={i18n.resolvedLanguage}
        onChange={(e) => void i18n.changeLanguage(e.target.value)}
      >
        {SUPPORTED_LANGUAGES.map((lng) => (
          <option key={lng} value={lng} lang={lng}>
            {NATIVE_NAMES[lng]}
          </option>
        ))}
      </select>
    </div>
  );
}

import { Select } from '@area/ui';
import { Globe } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { SUPPORTED_LANGUAGES } from '@/i18n/i18n';

/**
 * Language picker. Each language is named in itself (`Français`, `English`), so a user can find
 * theirs whatever the current language. The choice is saved by the i18n module.
 */
export function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const options = SUPPORTED_LANGUAGES.map((language) => ({
    id: language,
    label: i18n.getFixedT(language)('layout.languageName.default'),
    lang: language,
  }));

  return (
    <Select
      isLabelInline
      icon={Globe}
      label={t('layout.language.default')}
      placeholder={t('layout.language.default')}
      options={options}
      value={i18n.resolvedLanguage ?? null}
      onChange={(language) => void i18n.changeLanguage(language)}
    />
  );
}

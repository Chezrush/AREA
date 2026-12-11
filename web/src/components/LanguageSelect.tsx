import {
  Button,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  Select,
  SelectValue,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { type Language, SUPPORTED_LANGUAGES } from '@/i18n/i18n';

/**
 * Language picker of the header. Each language is named in itself (`Français`, `English`), so a
 * user can find theirs whatever the current language. The choice is saved by the i18n module.
 */
export function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const options = SUPPORTED_LANGUAGES.map((language: Language) => ({
    id: language,
    name: i18n.getFixedT(language)('layout.language.nativeName'),
  }));

  return (
    <Select
      value={i18n.resolvedLanguage ?? null}
      onChange={(language) => {
        if (typeof language === 'string') void i18n.changeLanguage(language);
      }}
    >
      <Label>{t('layout.language.label')}</Label>
      <Button>
        <SelectValue />
        <span aria-hidden="true">▾</span>
      </Button>
      <Popover>
        <ListBox items={options}>
          {(option) => (
            <ListBoxItem id={option.id} lang={option.id} textValue={option.name}>
              {option.name}
            </ListBoxItem>
          )}
        </ListBox>
      </Popover>
    </Select>
  );
}

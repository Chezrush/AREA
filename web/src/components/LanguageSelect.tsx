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
import styles from '@/components/LanguageSelect.module.css';
import { type Language, SUPPORTED_LANGUAGES } from '@/i18n/i18n';

/**
 * Language picker of the header. Each language is named in itself (`Français`, `English`), so a
 * user can find theirs whatever the current language. The choice is saved by the i18n module.
 */
export function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const options = SUPPORTED_LANGUAGES.map((language: Language) => ({
    id: language,
    name: i18n.getFixedT(language)('layout.languageName.default'),
  }));

  return (
    <Select
      className={styles.select}
      value={i18n.resolvedLanguage ?? null}
      onChange={(language) => {
        if (typeof language === 'string') void i18n.changeLanguage(language);
      }}
    >
      <Label>{t('layout.language.default')}</Label>
      <Button className={styles.trigger}>
        <SelectValue />
        <span aria-hidden="true">▾</span>
      </Button>
      <Popover className={styles.popover}>
        <ListBox items={options} className={styles.list}>
          {(option) => (
            <ListBoxItem
              className={styles.option}
              id={option.id}
              lang={option.id}
              textValue={option.name}
            >
              {option.name}
            </ListBoxItem>
          )}
        </ListBox>
      </Popover>
    </Select>
  );
}

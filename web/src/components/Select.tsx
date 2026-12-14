import {
  Select as AriaSelect,
  Button,
  FieldError,
  Header,
  Label,
  ListBox,
  ListBoxItem,
  ListBoxSection,
  Popover,
  SelectValue,
  Text,
} from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import styles from '@/components/Select.module.css';

const NO_VALUE = 'select:no-value';

/** A choice of a {@link Select}. */
export interface SelectOption {
  id: string;
  name: string;
  /** Language of the name, when it is not the language of the page. */
  lang?: string;
}

/** Choices of a {@link Select} shown under a common title. */
export interface SelectGroup {
  id: string;
  name: string;
  options: SelectOption[];
}

interface SelectProps {
  label: string;
  value: string | null;
  error?: string | undefined;
  onChange: (id: string) => void;
  options?: SelectOption[];
  groups?: SelectGroup[];
  placeholder?: string;
  isInline?: boolean;
  isRequired?: boolean;
  /** Adds a choice that gives back an empty value. */
  canBeEmpty?: boolean;
}

/** Drop-down list with its label. With groups, the choice is shown as `group · option`. */
export function Select({
  label,
  value,
  error,
  onChange,
  options = [],
  groups = [],
  placeholder,
  isInline = false,
  isRequired = false,
  canBeEmpty = false,
}: SelectProps) {
  const { t } = useTranslation();

  return (
    <AriaSelect
      className={`${styles.select} ${isInline ? styles.inline : styles.stacked}`}
      value={value}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
      onChange={(id) => {
        if (typeof id === 'string') onChange(id === NO_VALUE ? '' : id);
      }}
      {...(placeholder && { placeholder })}
    >
      <Label className={styles.label}>{label}</Label>
      <Button className={styles.trigger}>
        <SelectValue>
          {({ isPlaceholder, selectedText, defaultChildren }) =>
            isPlaceholder ? defaultChildren : selectedText
          }
        </SelectValue>
        <span aria-hidden="true">▾</span>
      </Button>
      {/* A button cannot carry aria-required: the description says it instead. */}
      {isRequired && (
        <Text slot="description" className={styles.hidden}>
          {t('select.required.default')}
        </Text>
      )}
      <FieldError className={styles.error}>
        <span aria-hidden="true">⚠ </span>
        {error}
      </FieldError>
      <Popover className={styles.popover}>
        <ListBox className={styles.list}>
          {canBeEmpty && renderOption({ id: NO_VALUE, name: t('select.empty.default') })}
          {options.map((option) => renderOption(option))}
          {groups.map((group) => (
            <ListBoxSection key={group.id} id={group.id}>
              <Header className={styles.group}>{group.name}</Header>
              {group.options.map((option) => renderOption(option, group.name))}
            </ListBoxSection>
          ))}
        </ListBox>
      </Popover>
    </AriaSelect>
  );
}

function renderOption({ id, name, lang }: SelectOption, groupName?: string) {
  return (
    <ListBoxItem
      key={id}
      id={id}
      className={styles.option}
      textValue={groupName ? `${groupName} · ${name}` : name}
      {...(lang && { lang })}
    >
      {name}
    </ListBoxItem>
  );
}

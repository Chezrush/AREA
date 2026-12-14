import {
  Select as AriaSelect,
  Button,
  Header,
  Label,
  ListBox,
  ListBoxItem,
  ListBoxSection,
  Popover,
  SelectValue,
} from 'react-aria-components';
import styles from '@/components/Select.module.css';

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
  onChange: (id: string) => void;
  options?: SelectOption[];
  groups?: SelectGroup[];
  placeholder?: string;
  isInline?: boolean;
}

/** Drop-down list with its label. With groups, the choice is shown as `group · option`. */
export function Select({
  label,
  value,
  onChange,
  options = [],
  groups = [],
  placeholder,
  isInline = false,
}: SelectProps) {
  return (
    <AriaSelect
      className={`${styles.select} ${isInline ? styles.inline : styles.stacked}`}
      value={value}
      onChange={(id) => {
        if (typeof id === 'string') onChange(id);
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
      <Popover className={styles.popover}>
        <ListBox className={styles.list}>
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

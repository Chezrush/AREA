import { ChevronDown } from 'lucide-react';
import { Button, ComboBox, Input } from 'react-aria-components';
import {
  FieldLabel,
  FieldNotes,
  type FieldTextProps,
  fieldBox,
  fieldInput,
  fieldRoot,
} from './field';
import { Icon } from './Icon';
import { type Option, OptionsPopover } from './options';

/** Props of {@link Combobox}. */
export interface ComboboxProps extends FieldTextProps {
  options: readonly Option[];
  /** Name of the button that opens the list. */
  openLabel: string;
  /** Shown when nothing matches what is typed. */
  emptyLabel: string;
  placeholder?: string;
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string | null) => void;
  isRequired?: boolean;
  isDisabled?: boolean;
}

/** A single choice in a list that can be filtered by typing. */
export function Combobox({
  label,
  hint,
  error,
  options,
  openLabel,
  emptyLabel,
  placeholder,
  value,
  defaultValue,
  onChange,
  isRequired = false,
  isDisabled = false,
}: ComboboxProps) {
  return (
    <ComboBox
      {...(value !== undefined && { value })}
      {...(defaultValue !== undefined && { defaultValue })}
      {...(onChange && { onChange: (key) => onChange(key === null ? null : String(key)) })}
      isRequired={isRequired}
      isDisabled={isDisabled}
      allowsEmptyCollection
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      <div className={fieldBox}>
        <Input {...(placeholder !== undefined && { placeholder })} className={fieldInput} />
        <Button
          aria-label={openLabel}
          className="-mr-3 inline-flex size-target shrink-0 cursor-pointer items-center justify-center rounded-full disabled:cursor-not-allowed"
        >
          <Icon icon={ChevronDown} size="sm" />
        </Button>
      </div>
      <FieldNotes hint={hint} error={error} />
      <OptionsPopover options={options} emptyLabel={emptyLabel} />
    </ComboBox>
  );
}

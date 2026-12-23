import { ChevronDown } from 'lucide-react';
import { Select as AriaSelect, Button, SelectValue } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldRoot } from './field';
import { Icon } from './Icon';
import { type Option, OptionsPopover } from './options';

/** Props of {@link Select}. */
export interface SelectProps extends FieldTextProps {
  options: readonly Option[];
  /** Shown while nothing is chosen. */
  placeholder: string;
  /** Id of the chosen option, when the parent holds it. */
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  name?: string;
  isRequired?: boolean;
  isDisabled?: boolean;
}

/** A single choice in a list that opens. */
export function Select({
  label,
  hint,
  error,
  options,
  placeholder,
  value,
  defaultValue,
  onChange,
  name,
  isRequired = false,
  isDisabled = false,
}: SelectProps) {
  return (
    <AriaSelect
      {...(value !== undefined && { value })}
      {...(defaultValue !== undefined && { defaultValue })}
      {...(onChange && { onChange: (key) => key !== null && onChange(String(key)) })}
      {...(name !== undefined && { name })}
      placeholder={placeholder}
      isRequired={isRequired}
      isDisabled={isDisabled}
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      <Button
        className={[
          'flex min-h-7 cursor-pointer items-center justify-between gap-2 rounded-field',
          'bg-surface px-4 text-left text-ink type-body',
          'disabled:cursor-not-allowed disabled:border-line disabled:bg-s2 disabled:text-ink-2',
          error === undefined ? 'border border-edge hover:border-ink' : 'border-2 border-danger',
        ].join(' ')}
      >
        <SelectValue className="truncate placeholder-shown:text-ink-2" />
        <Icon icon={ChevronDown} />
      </Button>
      <FieldNotes hint={hint} error={error} />
      <OptionsPopover options={options} />
    </AriaSelect>
  );
}

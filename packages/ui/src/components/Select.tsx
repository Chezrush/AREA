import { ChevronDown, type LucideIcon } from 'lucide-react';
import { Select as AriaSelect, Button, SelectValue } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldButton, fieldRoot } from './field';
import { Icon } from './Icon';
import { type Option, OptionsPopover } from './options';

/** Props of {@link Select}. */
export interface SelectProps extends FieldTextProps {
  options: readonly Option[];
  /** Shown while nothing is chosen. */
  placeholder: string;
  /** Decorative icon before the value. */
  icon?: LucideIcon;
  /** Id of the chosen option, when the parent holds it. */
  value?: string | null;
  defaultValue?: string;
  onChange?: (value: string) => void;
  name?: string;
  isRequired?: boolean;
  isDisabled?: boolean;
  /** Set to false where something else shows what it is, such as a column of a table. */
  isLabelVisible?: boolean;
  /** The label beside the field, as the choice of language above a page. */
  isLabelInline?: boolean;
}

/** A single choice in a list that opens. */
export function Select({
  label,
  hint,
  error,
  options,
  placeholder,
  icon,
  value,
  defaultValue,
  onChange,
  name,
  isRequired = false,
  isDisabled = false,
  isLabelVisible = true,
  isLabelInline = false,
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
      className={
        isLabelInline ? 'flex min-w-0 flex-wrap items-center gap-x-3 gap-y-[7px]' : fieldRoot
      }
    >
      <FieldLabel label={label} isHidden={!isLabelVisible} />
      <Button className={fieldButton(error !== undefined)}>
        {icon && <Icon icon={icon} />}
        <SelectValue className="min-w-0 flex-1 truncate placeholder-shown:text-ink-2" />
        <Icon icon={ChevronDown} size="sm" />
      </Button>
      <FieldNotes hint={hint} error={error} />
      <OptionsPopover options={options} />
    </AriaSelect>
  );
}

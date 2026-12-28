import { ChevronDown, type LucideIcon } from 'lucide-react';
import { Select as AriaSelect, Button, SelectValue, Text } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps, fieldButton, fieldRoot } from './field';
import { Icon } from './Icon';
import { type Option, type OptionGroup, OptionsPopover } from './options';

/** Props of {@link Select}. */
export interface SelectProps extends FieldTextProps {
  options?: readonly Option[];
  /** Choices under titles, after `options`. The chosen one is written as `group · option`. */
  groups?: readonly OptionGroup[];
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
  /** Read with the field, such as "Required": a button cannot be marked as required. */
  requiredLabel?: string;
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
  options = [],
  groups = [],
  placeholder,
  icon,
  value,
  defaultValue,
  onChange,
  name,
  isRequired = false,
  requiredLabel,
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
        <SelectValue className="min-w-0 flex-1 truncate placeholder-shown:text-ink-2">
          {({ isPlaceholder, selectedText, defaultChildren }) =>
            isPlaceholder ? defaultChildren : selectedText
          }
        </SelectValue>
        <Icon icon={ChevronDown} size="sm" />
      </Button>
      {requiredLabel !== undefined && (
        <Text slot="description" className="sr-only">
          {requiredLabel}
        </Text>
      )}
      <FieldNotes hint={hint} error={error} />
      <OptionsPopover options={options} groups={groups} />
    </AriaSelect>
  );
}

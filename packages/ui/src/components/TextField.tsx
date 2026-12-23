import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import {
  TextField as AriaTextField,
  type TextFieldProps as AriaTextFieldProps,
  Input,
  TextArea,
} from 'react-aria-components';
import {
  FieldLabel,
  FieldNotes,
  type FieldTextProps,
  fieldBox,
  fieldInput,
  fieldRoot,
} from './field';
import { Icon } from './Icon';

/** Props of {@link TextField}. */
export type TextFieldProps = FieldTextProps &
  Pick<
    AriaTextFieldProps,
    | 'value'
    | 'defaultValue'
    | 'onChange'
    | 'onBlur'
    | 'name'
    | 'type'
    | 'autoComplete'
    | 'isRequired'
    | 'isDisabled'
    | 'isReadOnly'
  > & {
    placeholder?: string;
    /** Decorative icon before the text. */
    icon?: LucideIcon;
    /** A control after the text, such as a ToolButton. */
    action?: ReactNode;
    /** Several lines of text. */
    isMultiline?: boolean;
  };

/** A labelled text input, of one line or several. */
export function TextField({
  label,
  hint,
  error,
  placeholder,
  icon,
  action,
  isMultiline = false,
  ...props
}: TextFieldProps) {
  const Control = isMultiline ? TextArea : Input;
  return (
    // "aria" validation: the form is not blocked by the browser, the message comes from `error`.
    <AriaTextField
      {...props}
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className={fieldRoot}
    >
      <FieldLabel label={label} />
      <div className={isMultiline ? `${fieldBox} items-start py-3` : fieldBox}>
        {icon && <Icon icon={icon} />}
        <Control
          {...(placeholder !== undefined && { placeholder })}
          {...(isMultiline && { rows: 4 })}
          className={fieldInput}
        />
        {action}
      </div>
      <FieldNotes hint={hint} error={error} />
    </AriaTextField>
  );
}

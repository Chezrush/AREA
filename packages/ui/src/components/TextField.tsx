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
    /** A control at the end of the label line, such as a ToolButton that inserts a value. */
    labelAction?: ReactNode;
    /** Several lines of text. */
    isMultiline?: boolean;
    /** Keeps the label for assistive technologies only, when a title beside the field names it. */
    isLabelHidden?: boolean;
  };

/** A labelled text input, of one line or several. */
export function TextField({
  label,
  hint,
  error,
  placeholder,
  icon,
  action,
  labelAction,
  isMultiline = false,
  isLabelHidden = false,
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
      {labelAction === undefined ? (
        <FieldLabel label={label} isHidden={isLabelHidden} />
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <FieldLabel label={label} isHidden={isLabelHidden} />
          {labelAction}
        </div>
      )}
      <div className={isMultiline ? `${fieldBox} min-h-[112px] items-start py-[10px]` : fieldBox}>
        {icon && <Icon icon={icon} />}
        <Control
          {...(placeholder !== undefined && { placeholder })}
          {...(isMultiline && { rows: 4 })}
          className={isMultiline ? `${fieldInput} py-[3px]` : fieldInput}
        />
        {action}
      </div>
      <FieldNotes hint={hint} error={error} />
    </AriaTextField>
  );
}

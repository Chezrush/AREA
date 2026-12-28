import type { LucideIcon } from 'lucide-react';
import type { ReactNode, Ref } from 'react';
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
    | 'inputMode'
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
    /** The field itself, such as to move the focus there or to read the place of the cursor. */
    inputRef?: Ref<HTMLInputElement | HTMLTextAreaElement>;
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
  inputRef,
  ...props
}: TextFieldProps) {
  const control = {
    ...(placeholder !== undefined && { placeholder }),
    className: isMultiline ? `${fieldInput} py-[3px]` : fieldInput,
  };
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
        {isMultiline ? (
          <TextArea {...control} ref={inputRef as Ref<HTMLTextAreaElement>} rows={4} />
        ) : (
          <Input {...control} ref={inputRef as Ref<HTMLInputElement>} />
        )}
        {action}
      </div>
      <FieldNotes hint={hint} error={error} />
    </AriaTextField>
  );
}

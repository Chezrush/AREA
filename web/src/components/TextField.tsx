import type { Ref } from 'react';
import {
  TextField as AriaTextField,
  type TextFieldProps as AriaTextFieldProps,
  FieldError,
  Input,
  Label,
  Text,
} from 'react-aria-components';
import styles from '@/components/TextField.module.css';

/** Props of {@link TextField}. Every text is already translated. */
export interface TextFieldProps
  extends Pick<
    AriaTextFieldProps,
    'autoComplete' | 'isRequired' | 'name' | 'onBlur' | 'onChange' | 'type' | 'value'
  > {
  /** Visible label. */
  label: string;
  /** Help shown under the label, such as the rule the value must follow. */
  description?: string | undefined;
  /** What is wrong and how to fix it. The field is marked invalid when it is set. */
  error?: string | undefined;
  /** The `<input>` element, so that a form can move focus to the first invalid field. */
  inputRef?: Ref<HTMLInputElement>;
}

/**
 * Text input with its label, its help and its error. Screen readers read the help and the error
 * with the field, which links to them through `aria-describedby`.
 */
export function TextField({ label, description, error, inputRef, ...field }: TextFieldProps) {
  return (
    // "aria": the browser's own messages follow its language, not the one chosen in the interface.
    <AriaTextField
      {...field}
      className={styles.field}
      isInvalid={Boolean(error)}
      validationBehavior="aria"
    >
      <Label className={styles.label}>{label}</Label>
      {description && (
        <Text slot="description" className={styles.description}>
          {description}
        </Text>
      )}
      <Input ref={inputRef} className={styles.input} />
      <FieldError className={styles.error}>
        <span aria-hidden="true">⚠ </span>
        {error}
      </FieldError>
    </AriaTextField>
  );
}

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

interface TextFieldProps
  extends Pick<
    AriaTextFieldProps,
    'autoComplete' | 'isRequired' | 'name' | 'onBlur' | 'onChange' | 'type' | 'value'
  > {
  label: string;
  description?: string | undefined;
  error?: string | undefined;
  inputRef?: Ref<HTMLInputElement>;
}

/** Text input with its label, its help and its error, linked together for screen readers. */
export function TextField({ label, description, error, inputRef, ...field }: TextFieldProps) {
  return (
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

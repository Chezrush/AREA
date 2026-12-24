import type { ReactNode } from 'react';
import { CheckboxGroup as AriaCheckboxGroup } from 'react-aria-components';
import { FieldLabel, FieldNotes, type FieldTextProps } from './field';

/** Props of {@link CheckboxGroup}. */
export interface CheckboxGroupProps extends FieldTextProps {
  /** Checkboxes, each with its `value`. */
  children: ReactNode;
  value?: string[];
  defaultValue?: string[];
  onChange?: (value: string[]) => void;
  isDisabled?: boolean;
  /** Two columns from 640 px, for short labels. */
  columns?: 1 | 2;
}

/** Several boxes that answer one question, under its label. */
export function CheckboxGroup({
  label,
  hint,
  error,
  children,
  columns = 1,
  ...props
}: CheckboxGroupProps) {
  return (
    <AriaCheckboxGroup
      {...props}
      validationBehavior="aria"
      isInvalid={error !== undefined}
      className="flex flex-col gap-1 text-ink"
    >
      <FieldLabel label={label} />
      <div className={`grid gap-x-6 ${columns === 2 ? 'sm:grid-cols-2' : ''}`}>{children}</div>
      <FieldNotes hint={hint} error={error} />
    </AriaCheckboxGroup>
  );
}

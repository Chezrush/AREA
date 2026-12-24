import { Check, CircleAlert, Minus } from 'lucide-react';
import { useId } from 'react';
import {
  Checkbox as AriaCheckbox,
  type CheckboxProps as AriaCheckboxProps,
} from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link Checkbox}. */
export type CheckboxProps = Pick<
  AriaCheckboxProps,
  | 'isSelected'
  | 'defaultSelected'
  | 'isIndeterminate'
  | 'onChange'
  | 'isDisabled'
  | 'isRequired'
  | 'name'
  | 'value'
> & {
  label: string;
  /** What is wrong and how to fix it. The box is invalid while it is set. */
  error?: string;
};

/** A box that is ticked or not, with its label. */
export function Checkbox({ label, error, ...props }: CheckboxProps) {
  const id = useId();
  return (
    <div className="flex flex-col">
      <AriaCheckbox
        {...props}
        // "aria" validation: a required box does not silently block its form.
        validationBehavior="aria"
        isInvalid={error !== undefined}
        {...(error !== undefined && { 'aria-describedby': id })}
        className="group flex min-h-target cursor-pointer items-center gap-3 text-ink type-body disabled:cursor-not-allowed disabled:opacity-55"
      >
        {({ isSelected, isIndeterminate }) => (
          <>
            <span className="flex size-5 shrink-0 items-center justify-center rounded-chip border-2 border-edge group-selected:border-ink group-selected:bg-ink group-selected:text-ground group-indeterminate:border-ink group-indeterminate:bg-ink group-indeterminate:text-ground group-focus-visible:outline-3 group-focus-visible:outline-offset-3 group-focus-visible:outline-accent">
              {isIndeterminate ? (
                <Icon icon={Minus} size="sm" />
              ) : (
                isSelected && <Icon icon={Check} size="sm" />
              )}
            </span>
            {label}
          </>
        )}
      </AriaCheckbox>
      {error !== undefined && (
        <p id={id} className="flex items-start gap-2 type-label text-danger">
          <Icon icon={CircleAlert} size="sm" />
          <span>{error}</span>
        </p>
      )}
    </div>
  );
}

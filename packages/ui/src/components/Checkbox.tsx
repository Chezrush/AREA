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
            <span
              className={[
                'flex size-[22px] shrink-0 items-center justify-center rounded-[6px] border-2 bg-surface',
                'group-selected:border-accent group-selected:bg-accent group-selected:text-on-accent',
                'group-indeterminate:border-accent group-indeterminate:bg-accent group-indeterminate:text-on-accent',
                'group-focus-visible:outline-3 group-focus-visible:outline-offset-3 group-focus-visible:outline-ink',
                error === undefined ? 'border-edge' : 'border-danger',
              ].join(' ')}
            >
              {(isSelected || isIndeterminate) && (
                <span className="flex motion-safe:animate-coche">
                  <Icon icon={isIndeterminate ? Minus : Check} size="sm" />
                </span>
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

import { CircleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const pill = tv({
  base: 'inline-flex min-h-6 max-w-full items-center gap-2 rounded-chip px-2 align-middle type-label',
  variants: { isError: { true: 'bg-danger-soft text-danger', false: 'bg-s2 text-ink' } },
});

/** Props of {@link ValuePill}. */
export type ValuePillProps = {
  /** The name of the value for a person, such as "Subject". */
  label: string;
  /** A small ServiceDrop of the step that gives the value. */
  mark?: ReactNode;
  onPress?: () => void;
} & (
  | { error?: false; errorLabel?: string }
  | {
      /** The reference no longer points to a value. */
      error: boolean;
      /** Read after the label, such as "missing value". */
      errorLabel: string;
    }
);

/** A value taken from an earlier step, such as `{{ trigger.subject }}`, shown by its name. */
export function ValuePill({ label, mark, onPress, error = false, errorLabel }: ValuePillProps) {
  const content = (
    <>
      {error && <Icon icon={CircleAlert} size="sm" />}
      {mark}
      <span className="truncate">{label}</span>
      {error && <span className="sr-only">{errorLabel}</span>}
    </>
  );
  const className = pill({ isError: error });
  return onPress ? (
    <Button onPress={onPress} className={`${className} cursor-pointer pressed:scale-95`}>
      {content}
    </Button>
  ) : (
    <span className={className}>{content}</span>
  );
}

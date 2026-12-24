import { CircleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button, Link } from 'react-aria-components';
import { tv } from 'tailwind-variants';
import { Icon } from './Icon';

const pill = tv({
  base: 'inline-flex max-w-full items-center gap-[6px] align-middle whitespace-nowrap',
  variants: {
    size: {
      inline:
        'min-h-[28px] rounded-chip py-[2px] pr-[9px] pl-1 text-[0.875rem] leading-tight font-medium',
      pick: 'min-h-target rounded-field py-[6px] pr-[14px] pl-2 type-label',
    },
    isError: { true: 'bg-danger-soft text-danger', false: 'bg-s2 text-ink' },
  },
});

/** Props of {@link ValuePill}. */
export type ValuePillProps = {
  /** The name of the value for a person, such as "Subject". */
  label: string;
  /** A small ServiceDrop of the step that gives the value. The pill shrinks it to a plain tile. */
  mark?: ReactNode;
  /** "pick" is the large pill of a list of values to choose from. */
  size?: 'inline' | 'pick';
  onPress?: () => void;
  /** Makes the pill a link, as the AREAs that depend on a service. */
  href?: string;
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
export function ValuePill({
  label,
  mark,
  size = 'inline',
  onPress,
  href,
  error = false,
  errorLabel,
}: ValuePillProps) {
  const content = (
    <>
      {error && <Icon icon={CircleAlert} size="sm" />}
      {mark && (
        <span className="flex *:rounded-[6px] *:bg-s1 *:text-[length:9px] *:text-ink *:shadow-none *:[--r:10px] *:after:hidden *:has-[img]:bg-orgeat">
          {mark}
        </span>
      )}
      <span className="truncate">{label}</span>
      {error && <span className="sr-only">{errorLabel}</span>}
    </>
  );
  const className = pill({ size, isError: error });
  // The pill stays small in a sentence; its target is taller than it looks.
  const pressable = `${className} relative cursor-pointer no-underline transition-transform duration-press after:absolute after:inset-x-0 after:top-1/2 after:h-target after:-translate-y-1/2 hover:bg-line motion-safe:pressed:scale-95`;
  if (href !== undefined) {
    return (
      <Link href={href} className={pressable}>
        {content}
      </Link>
    );
  }
  return onPress ? (
    <Button onPress={onPress} className={pressable}>
      {content}
    </Button>
  ) : (
    <span className={className}>{content}</span>
  );
}

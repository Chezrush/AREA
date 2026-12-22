import { type LucideIcon, X } from 'lucide-react';
import { Button as AriaButton } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

const chip = tv({
  base: 'inline-flex min-h-6 max-w-full items-center gap-1 rounded-full px-3 type-label',
  variants: {
    variant: {
      solid: 'bg-cassis text-orgeat',
      soft: 'bg-s2 text-ink',
      bare: 'px-0 text-ink',
    },
  },
});

/** Props of {@link Chip}. */
export type ChipProps = VariantProps<typeof chip> & {
  label: string;
  icon?: LucideIcon;
} & (
    | { onRemove?: never; removeLabel?: never }
    | {
        /** Adds a button that removes the chip. */
        onRemove: () => void;
        /** Name of that button, such as "Remove {label}". */
        removeLabel: string;
      }
  );

/** A short tag: a category, a value, an address already typed. */
export function Chip({ label, icon, variant = 'solid', onRemove, removeLabel }: ChipProps) {
  return (
    <span className={chip({ variant })}>
      {icon && <Icon icon={icon} size="sm" />}
      <span className="truncate">{label}</span>
      {onRemove && (
        <AriaButton
          aria-label={removeLabel}
          onPress={onRemove}
          className="-mr-2 inline-flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-full pressed:scale-95 hover:opacity-70"
        >
          <Icon icon={X} size="sm" />
        </AriaButton>
      )}
    </span>
  );
}

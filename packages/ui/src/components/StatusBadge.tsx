import type { LucideIcon } from 'lucide-react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

const badge = tv({
  base: 'inline-flex min-h-6 items-center gap-2 whitespace-nowrap rounded-full px-3 type-caption',
  variants: {
    kind: {
      ok: 'bg-success-soft text-success',
      bad: 'bg-danger-soft text-danger',
      warn: 'bg-warning-soft text-warning',
      live: 'bg-accent-soft text-on-accent-soft',
      neutral: 'bg-s2 text-ink-2',
      ink: 'bg-s2 text-ink',
    },
  },
});

/** The looks of {@link StatusBadge}. */
export type StatusKind = NonNullable<VariantProps<typeof badge>['kind']>;

/** Props of {@link StatusBadge}. */
export interface StatusBadgeProps {
  kind: StatusKind;
  /** A state is always an icon and a word, never a colour alone. */
  icon: LucideIcon;
  label: string;
}

/** The state of an AREA, a run or a connection. */
export function StatusBadge({ kind, icon, label }: StatusBadgeProps) {
  return (
    <span className={badge({ kind })}>
      <Icon icon={icon} size="sm" />
      {label}
    </span>
  );
}

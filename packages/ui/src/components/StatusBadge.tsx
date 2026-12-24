import { LoaderCircle, type LucideIcon } from 'lucide-react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

// Inside a block of an AREA a chip is written bare, or in cassis when it asks to be seen.
const bare =
  'in-data-area-block:bg-transparent in-data-area-block:px-0 in-data-area-block:text-inherit';
const solid = 'in-data-area-block:bg-cassis in-data-area-block:text-orgeat';

const badge = tv({
  base: 'inline-flex min-h-[28px] max-w-full items-center gap-[6px] whitespace-nowrap rounded-full py-[3px] pr-[11px] pl-2 font-web text-[length:0.8125rem] leading-[1.3] font-semibold in-data-area-block:min-h-[30px] in-data-area-block:text-[length:0.875rem]',
  variants: {
    kind: {
      ok: `bg-success-soft text-success ${bare}`,
      neutral: `bg-s2 text-ink-2 ${bare}`,
      live: `bg-accent-soft text-on-accent-soft ${solid}`,
      warn: `bg-warning-soft text-warning ${solid}`,
      bad: `bg-danger-soft text-danger ${solid}`,
      ink: 'bg-cassis text-orgeat',
    },
  },
});

/** The looks of {@link StatusBadge}. */
export type StatusKind = NonNullable<VariantProps<typeof badge>['kind']>;

/** Props of {@link StatusBadge}. */
export interface StatusBadgeProps {
  kind: StatusKind;
  /** A state is always an icon and a word, never a colour alone. The loader spins. */
  icon: LucideIcon;
  label: string;
}

/** The state of an AREA, a run or a connection. */
export function StatusBadge({ kind, icon, label }: StatusBadgeProps) {
  const motion =
    icon === LoaderCircle
      ? 'motion-safe:animate-spin'
      : kind === 'ok'
        ? 'motion-safe:animate-coche'
        : '';
  return (
    <span className={badge({ kind })}>
      <span className={`inline-flex ${motion}`}>
        <Icon icon={icon} size="sm" />
      </span>
      {label}
    </span>
  );
}

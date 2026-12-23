import type { LucideIcon } from 'lucide-react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

const drop = tv({
  base: 'inline-flex shrink-0 items-center justify-center rounded-[50%_50%_50%_50%/58%_58%_42%_42%]',
  variants: {
    color: {
      mandarine: 'bg-mandarine text-cassis',
      curacao: 'bg-curacao text-cassis',
      litchi: 'bg-litchi text-cassis',
      pistache: 'bg-pistache text-cassis',
      grenadine: 'bg-grenadine text-cassis',
      cassis: 'bg-cassis text-orgeat',
      off: 'bg-off text-off-ink',
    },
    size: {
      sm: 'size-6 type-caption',
      md: 'size-target type-label',
      lg: 'size-8 type-body-strong',
    },
  },
});

/** The colours a service can have. */
export type DropColor = NonNullable<VariantProps<typeof drop>['color']>;

/** Props of {@link ServiceDrop}. */
export interface ServiceDropProps {
  /** Two letters of the service. */
  mark: string;
  color?: DropColor;
  size?: VariantProps<typeof drop>['size'];
  icon?: LucideIcon;
}

/** The mark of a service. It is decorative: write the name of the service next to it. */
export function ServiceDrop({ mark, color = 'off', size = 'md', icon }: ServiceDropProps) {
  return (
    <span aria-hidden="true" className={drop({ color, size })}>
      {icon ? <Icon icon={icon} size="sm" /> : mark}
    </span>
  );
}

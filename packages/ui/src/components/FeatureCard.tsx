import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';
import { ServiceDrop } from './ServiceDrop';
import type { Tone } from './tones';

const feature = tv({
  slots: {
    root: 'flex min-w-0 gap-[18px] text-ink',
    title: '[overflow-wrap:anywhere]',
  },
  variants: {
    size: {
      sm: { root: 'gap-2 rounded-card p-4', title: 'type-body-strong' },
      lg: {
        root: 'rounded-[38px] p-[28px]',
        title: 'font-poster text-[2.8rem] leading-[0.9] font-black [font-stretch:64%]',
      },
    },
    layout: {
      column: { root: 'flex-col items-start' },
      row: { root: 'flex-row items-start' },
      // The title opens the sentence: a definition read in one go.
      inline: { root: 'flex-row items-start' },
    },
    isOutlined: { true: { root: 'border border-line' }, false: { root: 'bg-surface' } },
  },
});

/** Props of {@link FeatureCard}. */
export interface FeatureCardProps {
  /** Drawn in a drop. */
  icon: LucideIcon;
  tone?: Tone;
  title: string;
  /** Level of the title, 2 by default. */
  level?: 2 | 3;
  children: ReactNode;
  size?: VariantProps<typeof feature>['size'];
  /** "row" puts the drop beside the text, "inline" also runs the title into it. */
  layout?: VariantProps<typeof feature>['layout'];
  /** A border instead of a surface, for a side explanation. */
  isOutlined?: boolean;
  /** Between the title and the text when `layout` is "inline", such as ": ". */
  separator?: string;
}

/** One idea or one task, led by a drop: a role, an export, an explanation. */
export function FeatureCard({
  icon,
  tone = 'mandarine',
  title,
  level = 2,
  children,
  size = 'sm',
  layout = 'column',
  isOutlined = false,
  separator,
}: FeatureCardProps) {
  const slots = feature({ size, layout, isOutlined });
  const Tag = `h${level}` as const;
  return (
    <section className={slots.root()}>
      <ServiceDrop mark="" icon={icon} color={tone} size={size === 'lg' ? 'lg' : 'sm'} />
      <div className="flex w-full min-w-0 flex-col items-start gap-3">
        {layout === 'inline' ? (
          <div className="type-body">
            <Tag className="inline font-bold">{title}</Tag>
            {separator}
            {children}
          </div>
        ) : (
          <>
            <Tag className={slots.title()}>{title}</Tag>
            {children}
          </>
        )}
      </div>
    </section>
  );
}

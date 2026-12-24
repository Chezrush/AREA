import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';

const text = tv({
  variants: {
    variant: {
      body: 'type-body',
      strong: 'type-body-strong',
      label: 'type-label',
      caption: 'type-caption',
    },
    tone: {
      default: 'text-ink',
      muted: 'text-ink-2',
      danger: 'text-danger',
      success: 'text-success',
      warning: 'text-warning',
    },
  },
});

/** Props of {@link Text}. */
export type TextProps = VariantProps<typeof text> & {
  children: ReactNode;
  /** A paragraph by default. */
  as?: 'p' | 'span' | 'div';
  /** Leads the text, such as a footnote under a table. Decorative. */
  icon?: LucideIcon;
};

/** Running text in one of the styles of the design. */
export function Text({
  children,
  as: Tag = 'p',
  variant = 'body',
  tone = 'default',
  icon,
}: TextProps) {
  if (!icon) return <Tag className={text({ variant, tone })}>{children}</Tag>;
  return (
    <Tag className={`flex items-start gap-[10px] ${text({ variant, tone })}`}>
      <span className="flex pt-[2px]">
        <Icon icon={icon} size="sm" />
      </span>
      <span className="min-w-0">{children}</span>
    </Tag>
  );
}

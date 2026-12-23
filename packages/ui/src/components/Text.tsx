import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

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
};

/** Running text in one of the styles of the design. */
export function Text({ children, as: Tag = 'p', variant = 'body', tone = 'default' }: TextProps) {
  return <Tag className={text({ variant, tone })}>{children}</Tag>;
}

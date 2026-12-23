import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const heading = tv({
  base: 'text-ink',
  variants: {
    size: {
      hero: 'poster-hero',
      page: 'poster-page',
      section: 'poster-section',
      card: 'poster-card',
      title: 'type-title-2',
      subtitle: 'type-title-3',
    },
  },
});

type Size = NonNullable<VariantProps<typeof heading>['size']>;
type Level = 1 | 2 | 3 | 4 | 5 | 6;

const sizeByLevel: Record<Level, Size> = {
  1: 'page',
  2: 'section',
  3: 'title',
  4: 'subtitle',
  5: 'subtitle',
  6: 'subtitle',
};

/** Props of {@link Heading}. */
export interface HeadingProps {
  children: ReactNode;
  /** Place in the outline of the page. */
  level: Level;
  /** Look, when it must differ from the one of the level. */
  size?: Size;
}

/** A title. The level gives the structure, the size only the look. */
export function Heading({ children, level, size = sizeByLevel[level] }: HeadingProps) {
  const Tag = `h${level}` as const;
  return <Tag className={heading({ size })}>{children}</Tag>;
}

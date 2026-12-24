import type { ReactNode } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const heading = tv({
  base: 'text-ink',
  variants: {
    size: {
      hero: 'poster-hero text-balance [overflow-wrap:anywhere] max-sm:[font-size:clamp(2.5rem,13vw,4.4rem)]',
      page: 'poster-page text-balance [overflow-wrap:anywhere] max-sm:[font-size:clamp(2.5rem,13vw,4.4rem)]',
      banner:
        'poster-section text-balance [font-size:clamp(3rem,6vw,5rem)] [overflow-wrap:anywhere] max-sm:[font-size:clamp(1.75rem,8.6vw,2.5rem)]',
      section:
        'poster-section text-balance [overflow-wrap:anywhere] max-sm:[font-size:clamp(1.75rem,8.6vw,2.5rem)]',
      // The title of a card that says one thing, such as an expired invitation.
      message:
        'poster-section text-balance [font-size:4rem] [overflow-wrap:anywhere] max-sm:[font-size:clamp(1.75rem,8.6vw,2.5rem)]',
      card: 'poster-card text-balance [overflow-wrap:anywhere]',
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

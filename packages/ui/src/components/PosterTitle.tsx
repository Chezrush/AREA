import { useLayoutEffect, useRef } from 'react';
import { tv, type VariantProps } from 'tailwind-variants';

const title = tv({
  base: '[overflow-wrap:anywhere]',
  variants: {
    tone: { ink: 'text-ink', muted: 'text-ink-2' },
    size: {
      giant:
        'poster-hero [font-size:min(13rem,26vw)] max-[899px]:[font-size:23vw] max-sm:[font-size:clamp(2.5rem,13vw,4.4rem)]',
      hero: 'poster-hero max-sm:[font-size:clamp(2.5rem,13vw,4.4rem)]',
      // The title of a signed-out page, beside the card of the form.
      auth: 'poster-hero [font-size:min(10.5rem,12vw)] max-[899px]:[font-size:clamp(2.6rem,14vw,4rem)]',
      // The sign-in page, whose single word is the biggest of the product. It follows the width of
      // its column (a container), so that the word never breaks.
      signIn: 'poster-hero [font-size:min(13.2rem,25.5cqw)]',
      page: 'poster-page max-sm:[font-size:clamp(2.5rem,13vw,4.4rem)]',
    },
  },
});

/** Delay between two letters. */
const STEP_MS = 42;

/** Props of {@link PosterTitle}. */
export interface PosterTitleProps {
  /** The title. A line break starts a new line. */
  children: string;
  /** Place in the outline of the page, 1 by default. */
  level?: 1 | 2 | 3;
  size?: VariantProps<typeof title>['size'];
  /** "muted" is for a poster sentence that is not the title of the page, such as on an empty list. */
  tone?: 'ink' | 'muted';
}

/** A poster title whose letters rise one after the other, like jelly. Still under reduced motion. */
export function PosterTitle({
  children,
  level = 1,
  size = 'hero',
  tone = 'ink',
}: PosterTitleProps) {
  const Tag = `h${level}` as const;
  const ref = useRef<HTMLHeadingElement>(null);

  // The text is a dependency: new letters rise again.
  useLayoutEffect(() => {
    const heading = ref.current;
    const still =
      typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!heading || still || !children) return;
    const easing = getComputedStyle(heading).getPropertyValue('--area-ressort').trim();
    const running = [...heading.querySelectorAll<HTMLElement>('[data-letter]')].map((letter, i) =>
      letter.animate?.([{ transform: 'translateY(34%) scale(1.25, 0.1)' }, { transform: 'none' }], {
        duration: 900,
        delay: i * STEP_MS,
        easing: easing || 'ease-out',
        fill: 'backwards',
      }),
    );
    return () => {
      for (const animation of running) animation?.cancel();
    };
  }, [children]);

  return (
    <Tag ref={ref} className={title({ size, tone })}>
      <span className="sr-only">{children.replaceAll('\n', ' ')}</span>
      <span aria-hidden="true">
        {children.split('\n').map((line, l) => (
          // biome-ignore lint/suspicious/noArrayIndexKey: lines and letters never move
          <span key={l} className="block">
            {line.split(' ').map((word, w) => (
              // biome-ignore lint/suspicious/noArrayIndexKey: same
              <span key={w}>
                {w > 0 && ' '}
                {/* A word stays whole, and breaks only when it is wider than the line. */}
                <span className="inline-block max-w-full">
                  {[...word].map((letter, i) => (
                    <span
                      // biome-ignore lint/suspicious/noArrayIndexKey: same
                      key={i}
                      data-letter=""
                      className="inline-block origin-[50%_88%]"
                    >
                      {letter}
                    </span>
                  ))}
                </span>
              </span>
            ))}
          </span>
        ))}
      </span>
    </Tag>
  );
}

import { tv, type VariantProps } from 'tailwind-variants';

const logo = tv({
  base: 'w-fit shrink-0 self-start text-ink',
  variants: { size: { sm: 'h-[20px]', md: 'h-5', lg: 'h-[40px]' } },
});

// The outlines of the handover (logo.svg and logo-a.svg).
const word =
  'M4 42L20 12.5M30.5 4V42M46.5 42V4H59.0A10.75 10.75 0 0 1 59.0 25.5H46.5M58.5 25.5L69.5 42M105.5 4H85.5V42H105.5M85.5 23H102.5M120.0 42L136.0 12.5M146.5 4V42';
const lean = 'M17 46.5L33.5 22.5';
const stem = 'M47 17.5V46.5';

/** Props of {@link Logo}. */
export type LogoProps = VariantProps<typeof logo> & {
  /** The whole word, or the "A" alone. */
  variant?: 'word' | 'mark';
  /** The name of the product. */
  label?: string;
};

/** The AREA logo. It takes the colour of the text, except the leaning stroke of the mark. */
export function Logo({ variant = 'word', size = 'md', label = 'AREA' }: LogoProps) {
  const common = {
    fill: 'none',
    strokeLinecap: 'round',
    strokeLinejoin: 'round',
    className: logo({ size }),
  } as const;
  return variant === 'word' ? (
    <svg
      {...common}
      role="img"
      aria-label={label}
      viewBox="0 0 150.5 46"
      stroke="currentColor"
      strokeWidth="8"
    >
      <path d={word} />
    </svg>
  ) : (
    <svg
      {...common}
      role="img"
      aria-label={label}
      viewBox="0 0 64 64"
      stroke="currentColor"
      strokeWidth="11"
    >
      <path d={lean} className="stroke-mandarine" />
      <path d={stem} />
    </svg>
  );
}

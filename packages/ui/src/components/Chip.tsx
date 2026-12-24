import { type LucideIcon, X } from 'lucide-react';
import { Button as AriaButton, Link as AriaLink } from 'react-aria-components';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';
import { type Tone, tones } from './tones';

const chip = tv({
  base: 'inline-flex max-w-full items-center gap-[6px] rounded-full font-web leading-[1.2] tracking-[-0.01em]',
  variants: {
    variant: {
      solid: 'bg-cassis text-orgeat',
      soft: 'bg-s2 text-ink',
      bare: 'text-ink',
      // A value typed in a field, as TagField lists them.
      field: 'rounded-[9px] bg-s2 pl-[14px] text-ink',
    },
    isToned: {
      // A tag on a syrup.
      true: 'min-h-[32px] bg-(--tone) px-3 font-bold text-(--tone-ink) text-[0.8125rem]',
      false: 'min-h-[30px] py-1 font-semibold text-[0.875rem]',
    },
    hasIcon: { true: '', false: '' },
    // As tall as the buttons it stands beside.
    isLarge: { true: 'min-h-[46px] px-[18px]', false: '' },
  },
  compoundVariants: [
    { isToned: false, variant: ['solid', 'soft'], class: 'px-3' },
    { isToned: false, variant: ['solid', 'soft'], hasIcon: true, class: 'pl-[9px]' },
    { isToned: false, variant: 'field', class: 'min-h-[36px] pr-3' },
    { isLarge: true, variant: ['solid', 'soft'], class: 'px-[18px]' },
  ],
});

/** Props of {@link Chip}. */
export type ChipProps = Pick<VariantProps<typeof chip>, 'variant'> & {
  label: string;
  /** Makes the chip a tag in the colour of a syrup. It replaces the colours of the variant. */
  tone?: Tone;
  icon?: LucideIcon;
  /** As tall as a button, to stand in a row of actions. */
  isLarge?: boolean;
} & (
    | { onRemove?: never; removeLabel?: never; href?: never }
    /** The chip leads somewhere, such as to the AREA it names. */
    | { onRemove?: never; removeLabel?: never; href: string }
    | {
        href?: never;
        /** Adds a button that removes the chip. */
        onRemove: () => void;
        /** Name of that button, such as "Remove {label}". */
        removeLabel: string;
      }
  );

/** A short tag: a category, a value, an address already typed. */
export function Chip({
  label,
  icon,
  tone,
  variant = 'solid',
  isLarge = false,
  onRemove,
  removeLabel,
  href,
}: ChipProps) {
  const className = chip({
    variant,
    isToned: tone !== undefined,
    hasIcon: icon !== undefined,
    isLarge,
  });
  const classes = tone === undefined ? className : `${tones[tone]} ${className}`;
  if (href !== undefined) {
    return (
      // The pseudo-element keeps a 44 px target on the smaller chips.
      <AriaLink
        href={href}
        className={`${classes} relative cursor-pointer no-underline after:absolute after:inset-x-0 after:-inset-y-[7px] hover:underline`}
      >
        {icon && <Icon icon={icon} size="sm" />}
        <span className="truncate">{label}</span>
      </AriaLink>
    );
  }
  return (
    <span className={classes}>
      {icon && <Icon icon={icon} size="sm" />}
      <span className="truncate">{label}</span>
      {onRemove && (
        // The pseudo-element widens the 26 px button to a 44 px target.
        <AriaButton
          aria-label={removeLabel}
          onPress={onRemove}
          className="relative -mr-[6px] inline-flex size-[26px] shrink-0 cursor-pointer items-center justify-center rounded-full after:absolute after:-inset-[9px] hover:opacity-70 motion-safe:pressed:scale-95"
        >
          <Icon icon={X} size="sm" />
        </AriaButton>
      )}
    </span>
  );
}

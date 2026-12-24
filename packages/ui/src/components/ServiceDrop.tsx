import type { LucideIcon } from 'lucide-react';
import { tv, type VariantProps } from 'tailwind-variants';
import { Icon } from './Icon';
import { type Provider, providerLogos } from './ProviderLogo';
import { type Tone, tones } from './tones';

const drop = tv({
  base: [
    'relative inline-flex size-[calc(var(--r)*2)] shrink-0 items-center justify-center rounded-full',
    'bg-(--tone) text-(--tone-ink) font-web text-[length:calc(var(--r)*0.76)] leading-none font-bold tracking-[-0.045em]',
    'shadow-[0_calc(var(--r)*0.11)_0_var(--tone-side)]',
    // The reflection: an arc of light on the upper left of the drop.
    'after:absolute after:inset-[11%] after:rotate-[36deg] after:rounded-full after:border-transparent',
    'after:border-[length:max(2px,calc(var(--r)*0.085))] after:border-l-[rgb(255_255_255/0.72)]',
    'after:[clip-path:polygon(0_28%,50%_50%,0_72%)]',
  ],
  variants: {
    color: tones,
    size: {
      sm: '[--r:16px]',
      md: '[--r:22px]',
      lg: '[--r:29px]',
      // The sign of a whole card, such as "Confirm your address".
      hero: '[--r:38px] [&_svg]:size-[32px]',
      // A portrait: the person on their profile.
      xl: '[--r:56px]',
    },
    faint: {
      true: 'after:border-l-[rgb(255_255_255/0.22)]',
    },
    isLive: {
      true: 'motion-safe:animate-gelee',
    },
  },
});

/** The colours a service can have. */
export type DropColor = Tone;

/** Props of {@link ServiceDrop}. */
export interface ServiceDropProps {
  /** Two letters of the service. */
  mark: string;
  /** Draws the official logo instead of the letters, on a light drop. */
  provider?: Provider;
  color?: DropColor;
  size?: VariantProps<typeof drop>['size'];
  icon?: LucideIcon;
  /** The drop wobbles: its step is running. */
  isLive?: boolean;
}

/** The mark of a service. It is decorative: write the name of the service next to it. */
export function ServiceDrop({
  mark,
  color = 'off',
  size = 'md',
  icon,
  isLive = false,
  provider,
}: ServiceDropProps) {
  return (
    <span
      aria-hidden="true"
      className={drop({
        color: provider ? 'orgeat' : color,
        size,
        isLive,
        faint: !provider && (color === 'off' || color === 'cassis'),
      })}
    >
      {provider ? (
        <img src={providerLogos[provider]} alt="" className="size-[62%] object-contain" />
      ) : icon ? (
        <Icon icon={icon} size="sm" />
      ) : (
        mark
      )}
    </span>
  );
}

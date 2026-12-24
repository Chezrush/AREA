import type { Provider } from '@area/ui-tokens/logos';
import discord from '@area/ui-tokens/logos/discord.svg';
import github from '@area/ui-tokens/logos/github.svg';
import gmail from '@area/ui-tokens/logos/gmail.svg';
import microsoft from '@area/ui-tokens/logos/microsoft.svg';
import google from '@area/ui-tokens/logos/png/google.png';
import spotify from '@area/ui-tokens/logos/spotify.svg';
import twitch from '@area/ui-tokens/logos/twitch.svg';
import { tv, type VariantProps } from 'tailwind-variants';

export { type Provider, providerNames, providers } from '@area/ui-tokens/logos';

// Google's SVG paints its gradient with foreignObject, which not every browser draws in an image.
/** The address of each official logo. */
export const providerLogos: Record<Provider, string> = {
  google,
  discord,
  spotify,
  github,
  twitch,
  microsoft,
  gmail,
};

const disc = tv({
  base: 'inline-flex shrink-0 items-center justify-center rounded-full bg-orgeat',
  variants: { size: { sm: 'size-[24px]', md: 'size-[40px]', lg: 'size-[56px]' } },
});

/** Props of {@link ProviderLogo}. */
export type ProviderLogoProps = VariantProps<typeof disc> & {
  provider: Provider;
  /** Names the provider when no text beside the logo does. */
  label?: string;
};

/** The official logo of a provider on a light disc, so that it reads in both themes. */
export function ProviderLogo({ provider, size = 'md', label = '' }: ProviderLogoProps) {
  return (
    <span className={disc({ size })}>
      <img src={providerLogos[provider]} alt={label} className="size-[65%] object-contain" />
    </span>
  );
}

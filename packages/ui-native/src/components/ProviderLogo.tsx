import { palette } from '@area/ui-tokens';
import type { Provider } from '@area/ui-tokens/logos';
import discord from '@area/ui-tokens/logos/png/discord.png';
import github from '@area/ui-tokens/logos/png/github.png';
import gmail from '@area/ui-tokens/logos/png/gmail.png';
import google from '@area/ui-tokens/logos/png/google.png';
import microsoft from '@area/ui-tokens/logos/png/microsoft.png';
import spotify from '@area/ui-tokens/logos/png/spotify.png';
import twitch from '@area/ui-tokens/logos/png/twitch.png';
import { Image, type ImageSourcePropType, View } from 'react-native';

export { type Provider, providerNames, providers } from '@area/ui-tokens/logos';

/** The official logo of each provider. */
export const providerLogos: Record<Provider, ImageSourcePropType> = {
  google,
  discord,
  spotify,
  github,
  twitch,
  microsoft,
  gmail,
};

const sides = { sm: 24, md: 40, lg: 56 } as const;

/** Props of {@link ProviderLogo}. */
export interface ProviderLogoProps {
  provider: Provider;
  size?: keyof typeof sides;
  /** Names the provider when no text beside the logo does. */
  label?: string;
}

/** The official logo of a provider on a light disc, so that it reads in both themes. */
export function ProviderLogo({ provider, size = 'md', label }: ProviderLogoProps) {
  const side = sides[size];
  const image = Math.round(side * 0.65);
  return (
    <View
      accessible={label !== undefined}
      {...(label !== undefined && {
        accessibilityRole: 'image' as const,
        accessibilityLabel: label,
      })}
      style={{
        width: side,
        height: side,
        borderRadius: side / 2,
        backgroundColor: palette.orgeat,
        alignItems: 'center',
        justifyContent: 'center',
      }}
    >
      <Image
        source={providerLogos[provider]}
        resizeMode="contain"
        style={{ width: image, height: image }}
      />
    </View>
  );
}

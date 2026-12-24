import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Logo } from '../components/Logo';
import { ProviderLogo, providerNames, providers } from '../components/ProviderLogo';
import { Text } from '../components/Text';

const meta: Meta = { title: 'Foundations/Logos' };

export default meta;

/** The AREA logo, its icon and the official logos of the providers. */
export const Logos: StoryObj = {
  render: () => (
    <View style={{ gap: 24, padding: 16, width: 390 }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 24 }}>
        <Logo size="lg" />
        <Logo variant="mark" size="lg" />
        <Logo variant="app" size="lg" />
      </View>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 16 }}>
        {providers.map((provider) => (
          <View key={provider} style={{ alignItems: 'center', gap: 8, width: 72 }}>
            <ProviderLogo provider={provider} size="lg" />
            <Text>{providerNames[provider]}</Text>
          </View>
        ))}
      </View>
    </View>
  ),
};

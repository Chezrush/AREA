import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Sparkles } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { ServiceDrop } from './ServiceDrop';
import { StoreCard } from './StoreCard';

const meta = { title: 'Data/StoreCard' } satisfies Meta;

export default meta;

const drops = (
  <View style={{ flexDirection: 'row' }}>
    <ServiceDrop mark="Tw" color="orgeat" />
    <ServiceDrop mark="Di" color="curacao" />
  </View>
);

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 8 }}>
      <StoreCard
        color="curacao"
        title="Never miss a live"
        subtitle="Twitch and Discord"
        badge={{ label: 'Featured', icon: Sparkles }}
        illustration={drops}
        action={<Button label="See the template" variant="ink" size="sm" />}
      />
      <View style={{ flexDirection: 'row', gap: 8 }}>
        <View style={{ flex: 1 }}>
          <StoreCard
            color="mandarine"
            title="Tell everyone"
            subtitle="GitHub and Discord"
            illustration={drops}
            onPress={() => {}}
          />
        </View>
        <View style={{ flex: 1 }}>
          <StoreCard
            color="litchi"
            title="Share your song"
            subtitle="Spotify and Discord"
            illustration={drops}
            onPress={() => {}}
          />
        </View>
      </View>
    </View>
  ),
};

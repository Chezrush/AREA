import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, Unplug } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { ServiceCard } from './ServiceCard';

const meta = { title: 'Data/ServiceCard' } satisfies Meta;

export default meta;

const twitch = { name: 'Twitch', account: 'lea_live', mark: 'Tw', provider: 'twitch' as const };

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 16 }}>
      <ServiceCard
        {...twitch}
        state="attention"
        status={{ icon: Unplug, label: 'To reconnect' }}
        message="Twitch removed the access on 14 December. “Live Twitch” is waiting."
        action={<Button label="Reconnect Twitch" variant="cassis" isFullWidth />}
      />
      <ServiceCard
        {...twitch}
        state="connected"
        status={{ icon: CircleCheck, label: 'Connected' }}
        message="All good: “Live Twitch” starts again."
        isFresh
      />
    </View>
  ),
};

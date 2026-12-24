import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { NotificationPreview } from './NotificationPreview';
import { ServiceDrop } from './ServiceDrop';

const meta = { title: 'Feedback/NotificationPreview' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <NotificationPreview
        icon={<ServiceDrop mark="/1" color="mandarine" size="sm" />}
        app="AREA"
        time="now"
        title="Live Twitch failed"
        body="Twitch asks for a new authorisation."
      />
    </View>
  ),
};

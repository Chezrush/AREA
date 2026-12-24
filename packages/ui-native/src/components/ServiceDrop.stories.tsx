import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { ServiceDrop } from './ServiceDrop';

const meta = {
  title: 'Identity/ServiceDrop',
  component: ServiceDrop,
  args: { mark: 'Di' },
} satisfies Meta<typeof ServiceDrop>;

export default meta;

export const Tones: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 14, padding: 16 }}>
      {(['mandarine', 'curacao', 'litchi', 'pistache', 'grenadine', 'orgeat', 'off'] as const).map(
        (color) => (
          <ServiceDrop key={color} {...args} color={color} />
        ),
      )}
      <ServiceDrop {...args} color="curacao" size="lg" isLive />
    </View>
  ),
};

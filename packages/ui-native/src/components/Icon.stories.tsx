import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Bell } from 'lucide-react-native';
import { View } from 'react-native';
import { Icon } from './Icon';

const meta = {
  title: 'Identity/Icon',
  component: Icon,
  args: { icon: Bell },
} satisfies Meta<typeof Icon>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ flexDirection: 'row', gap: 12, padding: 16 }}>
      <Icon {...args} size="sm" />
      <Icon {...args} />
      <Icon {...args} size="lg" label="Notifications" />
    </View>
  ),
};

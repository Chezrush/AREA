import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Avatar, AvatarStack } from './Avatar';

const meta = {
  title: 'Identity/Avatar',
  component: Avatar,
  args: { initials: 'LM' },
} satisfies Meta<typeof Avatar>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
        {(['sm', 'md', 'lg', 'xl'] as const).map((size) => (
          <Avatar key={size} {...args} size={size} />
        ))}
        <Avatar initials="SL" color="curacao" shape="team" size="xl" />
      </View>
      <AvatarStack>
        <Avatar initials="LM" color="litchi" />
        <Avatar initials="HB" color="pistache" />
        <Avatar initials="IH" />
      </AvatarStack>
    </View>
  ),
};

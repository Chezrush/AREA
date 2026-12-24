import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Logo } from './Logo';

const meta = {
  title: 'Identity/Logo',
  component: Logo,
  args: {},
} satisfies Meta<typeof Logo>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      {(['sm', 'md', 'lg'] as const).map((size) => (
        <Logo key={size} size={size} />
      ))}
      <Logo variant="mark" size="lg" />
    </View>
  ),
};

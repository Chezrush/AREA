import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Spinner } from './Spinner';

const meta = {
  title: 'Feedback/Spinner',
  component: Spinner,
  args: { label: 'Loading' },
} satisfies Meta<typeof Spinner>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <Spinner {...args} size="sm" />
      <Spinner {...args} />
      <Spinner {...args} size="lg" />
    </View>
  ),
};

import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Divider } from './Divider';
import { Text } from './Text';

const meta = { title: 'Layout/Divider' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 10 }}>
      <Text>Above</Text>
      <Divider />
      <Text>Below</Text>
    </View>
  ),
};

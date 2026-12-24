import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { Skeleton } from './Skeleton';

const meta = { title: 'Feedback/Skeleton' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 16 }}>
      <Skeleton height="item" rows={2} />
      <Skeleton height="card" />
      <Skeleton rows={3} />
    </View>
  ),
};

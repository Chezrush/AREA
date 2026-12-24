import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { Tabs } from './Tabs';

const meta = { title: 'Navigation/Tabs' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 16 }}>
      <Tabs
        label="Filter"
        items={[
          { id: 'all', label: 'All' },
          { id: 'failed', label: 'Failures' },
          { id: 'reviews', label: 'Reviews', count: 2 },
        ]}
      />
      <Tabs
        label="Parts of the store"
        variant="accent"
        items={[
          { id: 'templates', label: 'Templates' },
          { id: 'services', label: 'Services' },
        ]}
      />
    </View>
  ),
};

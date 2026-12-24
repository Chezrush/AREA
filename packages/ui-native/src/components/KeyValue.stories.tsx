import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { KeyValue } from './KeyValue';

const meta = { title: 'Data/KeyValue' } satisfies Meta;

export default meta;

const rows = [
  { label: 'To', value: 'testers@example.org' },
  { label: 'Subject', value: 'To test: v2.3.8' },
];

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16, gap: 24 }}>
      <KeyValue rows={rows} />
      <KeyValue rows={rows} layout="stacked" />
    </View>
  ),
};

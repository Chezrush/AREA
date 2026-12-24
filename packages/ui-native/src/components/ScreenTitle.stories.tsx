import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';

import { ScreenTitle } from './ScreenTitle';

const meta = { title: 'Typography/ScreenTitle' } satisfies Meta;

export default meta;

const words1 = 'All good';
const words2 = 'Browse';
const words3 = 'History';
const words4 = 'My services';

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ paddingVertical: 16, gap: 16 }}>
      <ScreenTitle size="xl">{words1}</ScreenTitle>
      <ScreenTitle size="lg">{words2}</ScreenTitle>
      <ScreenTitle size="md">{words3}</ScreenTitle>
      <ScreenTitle size="sm">{words4}</ScreenTitle>
    </View>
  ),
};

import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { SegmentedControl } from './SegmentedControl';

const options = [
  { id: 'all', label: 'All' },
  { id: 'failed', label: 'Failures', count: 2 },
  { id: 'reviews', label: 'Reviews' },
];

const meta = {
  title: 'Forms/SegmentedControl',
  component: SegmentedControl,
  args: { label: 'Filter', options, selected: ['all'], onChange: () => {} },
} satisfies Meta<typeof SegmentedControl>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <SegmentedControl {...args} />
      <SegmentedControl {...args} isLabelVisible isMultiple selected={['failed', 'reviews']} />
    </View>
  ),
};

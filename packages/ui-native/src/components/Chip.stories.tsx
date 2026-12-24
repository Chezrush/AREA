import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Tag } from 'lucide-react-native';
import { View } from 'react-native';
import { Chip } from './Chip';

const meta = {
  title: 'Status/Chip',
  component: Chip,
  args: { label: 'release' },
} satisfies Meta<typeof Chip>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12, padding: 16 }}>
      <Chip {...args} />
      <Chip {...args} variant="soft" icon={Tag} />
      <Chip {...args} variant="bare" />
      <Chip {...args} tone="curacao" />
      <Chip {...args} variant="soft" onRemove={() => {}} removeLabel="Remove release" />
    </View>
  ),
};

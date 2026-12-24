import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { SearchField } from './SearchField';

const meta = {
  title: 'Forms/SearchField',
  component: SearchField,
  args: { label: 'Search', clearLabel: 'Clear', placeholder: 'Search' },
} satisfies Meta<typeof SearchField>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <SearchField {...args} />
      <SearchField {...args} isLabelVisible defaultValue="release" />
    </View>
  ),
};

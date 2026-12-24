import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Checkbox } from './Checkbox';

const meta = {
  title: 'Forms/Checkbox',
  component: Checkbox,
  args: { label: 'I accept the terms' },
} satisfies Meta<typeof Checkbox>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <Checkbox {...args} />
      <Checkbox {...args} defaultSelected />
      <Checkbox label="All the AREAs" isIndeterminate />
      <Checkbox {...args} error="Accept the terms to go on." />
      <Checkbox {...args} isDisabled />
    </View>
  ),
};

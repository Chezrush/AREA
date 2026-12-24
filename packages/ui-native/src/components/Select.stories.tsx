import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Select } from './Select';

const options = [
  { id: 'system', label: 'Same as the system' },
  { id: 'light', label: 'Light' },
  { id: 'dark', label: 'Dark' },
];

const meta = {
  title: 'Forms/Select',
  component: Select,
  args: { label: 'Theme', placeholder: 'Choose a theme', options },
} satisfies Meta<typeof Select>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <Select {...args} />
      <Select {...args} defaultValue="light" cancelLabel="Cancel" />
      <Select {...args} error="Choose a theme." />
    </View>
  ),
};

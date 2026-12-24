import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Switch } from './Switch';

const meta = {
  title: 'Forms/Switch',
  component: Switch,
  args: { label: 'Enable Triage of issues' },
} satisfies Meta<typeof Switch>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <Switch {...args} defaultSelected />
      <Switch {...args} />
      <Switch {...args} defaultSelected isDisabled />
      <Switch {...args} showLabel />
    </View>
  ),
};

import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Trash2 } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';

const meta = {
  title: 'Actions/Button',
  component: Button,
  args: { label: 'Save' },
} satisfies Meta<typeof Button>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      {(['primary', 'ink', 'line', 'soft', 'danger'] as const).map((variant) => (
        <Button key={variant} {...args} variant={variant} />
      ))}
      <Button label="Delete" size="sm" variant="soft" icon={Trash2} />
      <Button label="Save" isDisabled />
      <Button label="Save" isPending pendingLabel="Sending" />
      <Button label="Full width" isFullWidth />
    </View>
  ),
};

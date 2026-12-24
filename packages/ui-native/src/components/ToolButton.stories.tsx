import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Copy, Pencil, Trash2 } from 'lucide-react-native';
import { View } from 'react-native';
import { ToolButton } from './ToolButton';

const meta = {
  title: 'Actions/ToolButton',
  component: ToolButton,
  args: { icon: Pencil, label: 'Rename' },
} satisfies Meta<typeof ToolButton>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      <ToolButton icon={Pencil} label="Rename" />
      <ToolButton icon={Trash2} aria-label="Delete" />
      <ToolButton icon={Copy} label="Copy" isDisabled />
    </View>
  ),
};

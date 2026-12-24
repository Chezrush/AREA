import type { Meta, StoryObj } from '@storybook/react-vite';
import { Copy, Ellipsis, Trash2 } from 'lucide-react';
import { Menu } from './Menu';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'Overlays/Menu' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Menu
      trigger={<ToolButton icon={Ellipsis} aria-label="Actions" />}
      onAction={() => {}}
      items={[
        { id: 'copy', label: 'Duplicate', icon: Copy },
        { id: 'delete', label: 'Delete', icon: Trash2, isDanger: true },
      ]}
    />
  ),
};

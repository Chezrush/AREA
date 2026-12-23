import type { Meta, StoryObj } from '@storybook/react-vite';
import { Copy } from 'lucide-react';
import { ToolButton } from './ToolButton';
import { Tooltip } from './Tooltip';

const meta: Meta = { title: 'Overlays/Tooltip' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Tooltip text="Duplicate">
      <ToolButton icon={Copy} aria-label="Duplicate" />
    </Tooltip>
  ),
};

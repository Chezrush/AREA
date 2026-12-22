import type { Meta, StoryObj } from '@storybook/react-vite';
import { Pencil } from 'lucide-react';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'Base/ToolButton' };

export default meta;

export const WithLabel: StoryObj = { render: () => <ToolButton icon={Pencil} label="Edit" /> };

export const IconOnly: StoryObj = {
  render: () => <ToolButton icon={Pencil} aria-label="Edit" />,
};

export const Disabled: StoryObj = {
  render: () => <ToolButton icon={Pencil} label="Edit" isDisabled />,
};

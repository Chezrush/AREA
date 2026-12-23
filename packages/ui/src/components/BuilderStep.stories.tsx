import type { Meta, StoryObj } from '@storybook/react-vite';
import { Copy, Trash2 } from 'lucide-react';
import { BuilderStep, EmptyStep } from './BuilderStep';
import { ServiceDrop } from './ServiceDrop';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'AREA/BuilderStep' };

export default meta;

const mark = <ServiceDrop mark="Gm" color="grenadine" />;

export const States: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <BuilderStep mark={mark} title="New email" subtitle="Gmail" />
      <BuilderStep
        mark={mark}
        title="New email"
        subtitle="Gmail"
        isSelected
        tools={
          <>
            <ToolButton icon={Copy} label="Duplicate" />
            <ToolButton icon={Trash2} label="Delete" />
          </>
        }
      />
      <BuilderStep mark={mark} title="New email" error="Connect Gmail to use it" />
      <BuilderStep mark={mark} title="New email" subtitle="Running" isLive />
      <EmptyStep label="Add a reaction" onPress={() => {}} />
    </div>
  ),
};

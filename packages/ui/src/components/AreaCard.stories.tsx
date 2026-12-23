import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck } from 'lucide-react';
import { AreaCard } from './AreaCard';
import { FlowChain } from './FlowChain';
import { StatusBadge } from './StatusBadge';
import { Switch } from './Switch';

const meta: Meta = { title: 'AREA/AreaCard' };

export default meta;

const chain = (
  <FlowChain
    summary="Gmail, then Discord"
    steps={[
      { id: 'a', mark: 'Gm', color: 'grenadine' },
      { id: 'b', mark: 'Di', color: 'curacao' },
    ]}
  />
);

export const OnAndPaused: StoryObj = {
  render: () => (
    <div className="flex max-w-lg flex-col gap-3">
      <AreaCard
        name="Mail to Discord"
        href="#mail"
        chain={chain}
        status={<StatusBadge kind="ok" icon={CircleCheck} label="Succeeded" />}
        meta="2 minutes ago"
        actions={<Switch label="Enable Mail to Discord" defaultSelected />}
      />
      <AreaCard
        name="Weekly report"
        href="#report"
        chain={chain}
        isPaused
        actions={<Switch label="Enable Weekly report" />}
      />
    </div>
  ),
};

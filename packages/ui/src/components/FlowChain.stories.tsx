import type { Meta, StoryObj } from '@storybook/react-vite';
import { FlowChain } from './FlowChain';

const meta: Meta = { title: 'AREA/FlowChain' };

export default meta;

const steps = [
  { id: 'a', mark: 'Gm', color: 'grenadine' as const },
  { id: 'b', mark: 'Di', color: 'curacao' as const },
  { id: 'c', mark: 'Sp', color: 'pistache' as const },
];

export const AtRestAndLive: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-4">
      <FlowChain steps={steps} summary="Gmail, Discord, then Spotify" />
      <FlowChain steps={steps} summary="Discord is running" activeIndex={1} />
    </div>
  ),
};

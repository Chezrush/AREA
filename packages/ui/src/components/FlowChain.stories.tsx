import type { Meta, StoryObj } from '@storybook/react-vite';
import { FlowChain } from './FlowChain';

const meta: Meta = { title: 'AREA/FlowChain' };

export default meta;

const steps = [
  { id: 'a', mark: 'Gh' },
  { id: 'b', mark: 'Di' },
  { id: 'c', mark: 'Gm' },
  { id: 'd', mark: 'Gc' },
];
const pair = steps.slice(0, 2);

export const OnABlock: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-6 rounded-block bg-curacao p-6 [--creux-ink:#e9cdd4] [--creux:var(--area-cassis)]">
      <FlowChain steps={steps} summary="All passed" />
      <FlowChain steps={steps} summary="Discord is running" activeIndex={1} />
      <FlowChain steps={steps} summary="Paused" isOff />
      <FlowChain steps={pair} summary="GitHub and Discord are disconnected" isDisconnected />
      <FlowChain steps={pair} summary="Connecting" isDisconnected isConnecting />
    </div>
  ),
};

export const InRows: StoryObj = {
  render: () => (
    <div className="flex flex-col items-start gap-5 rounded-card bg-surface p-5">
      <FlowChain size="sm" steps={pair} summary="GitHub, then Discord" />
      <FlowChain size="sm" steps={steps} summary="Four services" />
      <FlowChain size="sm" tone="mandarine" steps={steps} summary="Running" activeIndex={2} />
      <FlowChain size="sm" tone="grenadine" steps={pair} summary="Broken" isDisconnected />
    </div>
  ),
};

import type { Meta, StoryObj } from '@storybook/react-vite';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'AREA/StatusBadge' };

export default meta;

export const RunStates: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-3">
      {Object.entries(runStatus).map(([state, look]) => (
        <StatusBadge key={state} {...look} label={state} />
      ))}
    </div>
  ),
};

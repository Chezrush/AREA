import type { Meta, StoryObj } from '@storybook/react-vite';
import { StepConnector } from './StepConnector';

const meta: Meta = { title: 'AREA/StepConnector' };

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <div className="flex gap-7">
      <StepConnector />
      <StepConnector onInsert={() => {}} insertLabel="Add a step" />
      <StepConnector branch="otherwise" />
      <StepConnector isLive />
    </div>
  ),
};

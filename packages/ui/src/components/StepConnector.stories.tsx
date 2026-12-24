import type { Meta, StoryObj } from '@storybook/react-vite';
import { StepConnector } from './StepConnector';

const meta: Meta = { title: 'AREA/StepConnector' };

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <div className="grid grid-cols-4 items-start gap-4">
      <StepConnector />
      <StepConnector isFromTrigger onInsert={() => {}} insertLabel="Add a step" />
      <StepConnector onInsert={() => {}} insertLabel="Add a step" />
      <StepConnector branch="Otherwise" />
      <StepConnector isDone />
      <StepConnector isLive />
      <StepConnector endLabel="End" />
    </div>
  ),
};

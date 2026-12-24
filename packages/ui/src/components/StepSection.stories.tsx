import type { Meta, StoryObj } from '@storybook/react-vite';
import { Select } from './Select';
import { StepSection } from './StepSection';
import { Text } from './Text';

const meta: Meta = { title: 'Structure/StepSection' };

export default meta;

export const Installation: StoryObj = {
  render: () => (
    <div className="flex max-w-[560px] flex-col gap-4">
      <StepSection number={1} title="Your accounts" state="done" stateLabel="done">
        <Select
          label="GitHub account"
          placeholder="Choose"
          options={[{ id: 'lea', label: 'lea-martin' }]}
        />
      </StepSection>
      <StepSection number={2} title="Settings to fill" state="current" stateLabel="in progress">
        <Text>Choose the watched repository.</Text>
      </StepSection>
      <StepSection number={3} title="Confirm" state="upcoming" stateLabel="not yet">
        <Text tone="muted">Nothing is created yet.</Text>
      </StepSection>
    </div>
  ),
};

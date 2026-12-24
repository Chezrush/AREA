import type { Meta, StoryObj } from '@storybook/react-vite';
import { RolloutSteps } from './RolloutSteps';

const meta: Meta = { title: 'Back-office/RolloutSteps' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <RolloutSteps
      label="Release"
      hasRails
      stateLabels={{ done: 'Done', current: 'In progress', todo: 'To do' }}
      steps={[
        { id: '5', label: '5 %', note: 'Done on 12 Dec', state: 'done' },
        { id: '25', label: '25 %', note: 'Since yesterday', state: 'current', mark: '25 %' },
        { id: '100', label: '100 %', note: 'Next step', state: 'todo', mark: '100 %' },
      ]}
    />
  ),
};

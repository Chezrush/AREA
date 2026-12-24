import type { Meta, StoryObj } from '@storybook/react-vite';
import { RunTimeline } from './RunTimeline';

const meta: Meta = { title: 'AREA/RunTimeline' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <RunTimeline
      label="Run of Mail to Discord"
      steps={[
        { id: '1', title: 'New email', state: 'succeeded', stateLabel: 'Succeeded', time: '14:02' },
        {
          id: '2',
          title: 'Post a message',
          state: 'retrying',
          stateLabel: 'Retrying',
          detail: <p className="type-caption text-ink-2">Discord did not answer in time.</p>,
        },
        { id: '3', title: 'Add to playlist', state: 'queued', stateLabel: 'Queued' },
      ]}
    />
  ),
};

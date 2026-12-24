import type { Meta, StoryObj } from '@storybook/react-vite';
import { RunTimeline } from './RunTimeline';
import { ServiceDrop } from './ServiceDrop';

const meta: Meta = { title: 'AREA/RunTimeline' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <RunTimeline
      label="Run of Mail to Discord"
      steps={[
        {
          id: '1',
          title: 'A release is published',
          subtitle: 'GitHub · area',
          mark: <ServiceDrop mark="Gh" color="cassis" />,
          state: 'succeeded',
          stateLabel: 'Succeeded',
          time: '0.3 s',
          attempts: '1 attempt',
          panels: [
            {
              title: 'Received',
              rows: [
                { label: 'Version', value: 'v2.4.0' },
                { label: 'Notes', value: 'New builder, dark mode' },
              ],
            },
            { title: 'Produced', rows: [{ label: 'Link', value: 'github.com/area/v2.4.0' }] },
          ],
          note: 'Otherwise: nothing to do, branch not used',
        },
        {
          id: '2',
          title: 'Send an email',
          subtitle: 'Gmail · testers',
          mark: <ServiceDrop mark="Gm" color="grenadine" />,
          state: 'failed',
          stateLabel: 'Failed',
          attempts: '3 attempts',
          detail: <p className="type-label">Gmail refused to send the email.</p>,
        },
        {
          id: '3',
          title: 'Add a task',
          mark: <ServiceDrop mark="Td" />,
          state: 'queued',
          stateLabel: 'Not run',
        },
      ]}
    />
  ),
};

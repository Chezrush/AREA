import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { LoaderCircle } from 'lucide-react-native';
import { View } from 'react-native';
import { LiveRun } from './LiveRun';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';
import { StepList } from './StepList';

const meta = {
  title: 'AREA/LiveRun',
  component: LiveRun,
} satisfies Meta<typeof LiveRun>;

export default meta;

const steps = [
  { id: 'gh', mark: 'Gh' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di' },
  { id: 'gm', mark: 'Gm' },
  { id: 'gc', mark: 'Gc' },
  { id: 'td', mark: 'Td' },
];

export const Running: StoryObj = {
  render: () => (
    <View style={{ width: 390, height: 844 }}>
      <LiveRun
        title="Release announcement"
        meta="Release v2.4.0 · started at 14:32"
        header={<StatusBadge kind="ink" icon={LoaderCircle} label="Step 4 of 6" />}
        chain={{ steps, summary: 'Step 4 of 6, Gmail', activeIndex: 3 }}
      >
        <StepList
          label="Steps"
          steps={[
            {
              id: '1',
              title: 'A release is published',
              subtitle: 'GitHub',
              status: <StatusBadge {...runStatus.succeeded} label="Passed" />,
            },
            {
              id: '2',
              title: 'Mail to the testers',
              subtitle: 'Gmail',
              status: <StatusBadge {...runStatus.running} label="Running" />,
            },
            {
              id: '3',
              title: 'Calendar event',
              subtitle: 'Google Calendar',
              isAhead: true,
              status: <StatusBadge {...runStatus.queued} label="Queued" />,
            },
          ]}
        />
      </LiveRun>
    </View>
  ),
};

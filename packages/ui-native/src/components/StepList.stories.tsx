import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, ListOrdered, LoaderCircle } from 'lucide-react-native';
import { View } from 'react-native';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';
import { StepList } from './StepList';

const meta = {
  title: 'Automation/StepList',
  component: StepList,
} satisfies Meta<typeof StepList>;

export default meta;

export const Running: StoryObj = {
  render: () => (
    <View style={{ width: 390, padding: 18 }}>
      <StepList
        label="Steps, read only"
        steps={[
          {
            id: '1',
            title: 'A release is published',
            subtitle: 'GitHub',
            mark: <ServiceDrop mark="Gh" color="cassis" size="sm" />,
            status: <StatusBadge kind="ok" icon={CircleCheck} label="Passed" />,
          },
          {
            id: '2',
            title: 'It is not a prerelease',
            subtitle: 'Condition',
            note: 'Otherwise: nothing, the AREA stops there.',
          },
          {
            id: '3',
            title: 'Mail to the testers',
            subtitle: 'Gmail',
            status: <StatusBadge kind="live" icon={LoaderCircle} label="Running" />,
          },
          {
            id: '4',
            title: 'Calendar event',
            subtitle: 'Google Calendar',
            isAhead: true,
            status: <StatusBadge kind="neutral" icon={ListOrdered} label="Queued" />,
          },
        ]}
      />
    </View>
  ),
};

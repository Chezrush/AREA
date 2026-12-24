import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { runStatus } from './run-status';
import { StatusBadge } from './StatusBadge';

const meta = {
  title: 'Status/StatusBadge',
  component: StatusBadge,
  args: { kind: 'live', icon: runStatus.running.icon, label: 'running' },
} satisfies Meta<typeof StatusBadge>;

export default meta;

export const RunStates: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12, padding: 16 }}>
      {Object.entries(runStatus).map(([state, { kind, icon }]) => (
        <StatusBadge key={state} kind={kind} icon={icon} label={state} />
      ))}
    </View>
  ),
};

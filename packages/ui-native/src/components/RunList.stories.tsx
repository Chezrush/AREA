import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { RunList, RunRow } from './RunList';
import { runStatus } from './run-status';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';

const meta = { title: 'AREA/RunList', component: RunList } satisfies Meta<typeof RunList>;

export default meta;

export const Today: StoryObj = {
  render: () => (
    <View style={{ padding: 16 }}>
      <RunList title="Today">
        <RunRow
          time="14:32"
          title="Release announcement"
          subtitle="Release v2.4.0"
          status={<StatusBadge {...runStatus.running} label="Running" />}
          mark={<ServiceDrop mark="Gm" color="grenadine" size="sm" />}
          onPress={() => {}}
        />
        <RunRow
          time="14:20"
          title="Issue triage"
          subtitle="Issue #212"
          status={<StatusBadge {...runStatus.succeeded} label="Passed" />}
          mark={<ServiceDrop mark="Gh" color="cassis" size="sm" />}
          onPress={() => {}}
        />
        <RunRow
          time="11:48"
          title="Issue triage"
          subtitle="Discord did not answer. Next attempt at 14:50"
          status={<StatusBadge {...runStatus.rejected} label="Refused" />}
          mark={<ServiceDrop mark="Di" color="curacao" size="sm" />}
        />
      </RunList>
    </View>
  ),
};

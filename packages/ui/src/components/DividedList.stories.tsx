import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck, Layers } from 'lucide-react';
import { DividedList, DividedRow } from './DividedList';
import { Meter } from './Meter';
import { Panel } from './Panel';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'Data/DividedList' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <Panel title="Progress">
      <DividedList>
        <DividedRow
          leading={<ServiceDrop mark="" icon={Layers} color="pistache" />}
          title="AREA"
          subtitle="3 AREA and their settings"
          trailing={<StatusBadge kind="ok" icon={CircleCheck} label="Done" />}
        />
        <DividedRow title="Runs" subtitle="1 204 runs and their logs">
          <Meter label="Runs deleted" value={820} max={1204} valueLabel="820 of 1 204" />
        </DividedRow>
      </DividedList>
    </Panel>
  ),
};

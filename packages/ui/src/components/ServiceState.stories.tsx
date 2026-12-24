import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck, Clock } from 'lucide-react';
import { ServiceDrop } from './ServiceDrop';
import { ServiceState } from './ServiceState';
import { StatusBadge } from './StatusBadge';

const meta: Meta = { title: 'Data/ServiceState' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-2">
      <ServiceState
        drop={<ServiceDrop mark="Gh" color="cassis" />}
        name="GitHub"
        status={<StatusBadge kind="ok" icon={CircleCheck} label="Done" />}
      />
      <ServiceState
        drop={<ServiceDrop mark="Sp" color="pistache" />}
        name="Spotify"
        status={<StatusBadge kind="neutral" icon={Clock} label="Waiting" />}
      />
    </div>
  ),
};

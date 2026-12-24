import type { Meta, StoryObj } from '@storybook/react-vite';
import { Server, Stamp, TriangleAlert } from 'lucide-react';
import { StatusBadge } from './StatusBadge';
import { StatusCard } from './StatusCard';

const meta: Meta = { title: 'Data/StatusCard' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-3">
      <StatusCard
        icon={Server}
        tone="pistache"
        title="API"
        badge={<StatusBadge kind="warn" icon={TriangleAlert} label="Degraded" />}
        detail="p95 182 ms"
        href="#api"
      />
      <StatusCard
        icon={Stamp}
        title="3 approvals pending"
        detail="One account, one send"
        href="#a"
      />
    </div>
  ),
};

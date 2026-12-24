import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowLeftRight, CircleCheck, Unplug } from 'lucide-react';
import { Button } from './Button';
import { CardGrid } from './CardGrid';
import { Chip } from './Chip';
import { PointList } from './PointList';
import { ServiceCard } from './ServiceCard';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';
import { ToolButton } from './ToolButton';

const meta: Meta = { title: 'AREA/ServiceCard' };

export default meta;

export const Connected: StoryObj = {
  render: () => (
    <CardGrid size="lg">
      <ServiceCard
        name="GitHub"
        mark={<ServiceDrop mark="Gh" color="cassis" size="lg" />}
        account="lea-martin"
        detail="Since 2 September"
        status={<StatusBadge kind="ok" icon={CircleCheck} label="Connected" />}
        actions={
          <>
            <Button size="sm" variant="soft" icon={ArrowLeftRight} label="Change account" />
            <ToolButton icon={Unplug} label="Disconnect" />
          </>
        }
      >
        <PointList
          title="What AREA can do"
          points={[
            { id: 'read', text: 'Read your repositories and releases', marker: 'check' },
            { id: 'comment', text: 'Read and comment the issues', marker: 'check' },
          ]}
        />
        <div className="flex flex-wrap gap-2">
          <Chip label="Publishing a release" />
          <Chip label="Issue triage" />
        </div>
      </ServiceCard>
      <ServiceCard
        name="Spotify"
        mark={<ServiceDrop mark="Sp" color="pistache" size="lg" />}
        account="lea.m"
      >
        <div className="grid grid-cols-2 gap-3">
          <PointList title="Can trigger" points={[{ id: 'play', text: 'A track is played' }]} />
          <PointList title="Can do" points={[{ id: 'add', text: 'Add to a playlist' }]} />
        </div>
      </ServiceCard>
    </CardGrid>
  ),
};

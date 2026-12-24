import type { Meta, StoryObj } from '@storybook/react-vite';
import { CircleCheck, CirclePause, LoaderCircle, Unplug } from 'lucide-react';
import { AreaCard, AreaStack } from './AreaCard';
import { Button } from './Button';
import { FlowChain } from './FlowChain';
import { StatusBadge } from './StatusBadge';
import { Switch } from './Switch';

const meta: Meta = { title: 'AREA/AreaCard' };

export default meta;

const steps = (...marks: string[]) => marks.map((mark, i) => ({ id: `${i}`, mark }));

export const Stack: StoryObj = {
  render: () => (
    <div className="pb-8">
      <AreaStack label="All AREAs">
        <AreaCard
          key="live"
          name="Live Twitch"
          href="#live"
          needsAction
          description="When a channel goes live, tell me on Discord"
          services="Twitch → Discord"
          chain={<FlowChain steps={steps('Tw', 'Di')} summary="Disconnected" isDisconnected />}
          status={<StatusBadge kind="warn" icon={Unplug} label="Reconnect" />}
          meta="Monday 20:15 · Failed"
          actions={<Switch label="Enable Live Twitch" defaultSelected />}
          notice="Twitch asks for a new authorisation. Alerts resume once it is done."
          callToAction={<Button variant="cassis" size="sm" label="Reconnect Twitch" />}
        />
        <AreaCard
          key="release"
          name="Publishing a release"
          href="#release"
          description="When a release is published, tell the team"
          services="GitHub → Discord → Gmail → Calendar → To Do"
          chain={
            <FlowChain
              steps={steps('Gh', 'Di', 'Gm', 'Gc', 'Td')}
              summary="Gmail is running"
              activeIndex={2}
            />
          }
          status={<StatusBadge kind="live" icon={LoaderCircle} label="Running" />}
          meta="Step 3 of 5 · 14:32"
          actions={<Switch label="Enable Publishing a release" defaultSelected />}
        />
        <AreaCard
          key="issues"
          name="Sorting issues"
          href="#issues"
          tone="curacao"
          description="When an issue arrives, send it to the right channel"
          chain={<FlowChain steps={steps('Gh', 'Di', 'Gh', 'Di')} summary="All passed" />}
          status={<StatusBadge kind="ok" icon={CircleCheck} label="On" />}
          meta="12 min ago · Succeeded"
          actions={<Switch label="Enable Sorting issues" defaultSelected />}
        />
        <AreaCard
          key="artist"
          name="My artist of the moment"
          href="#artist"
          tone="litchi"
          isPaused
          description="When I play my artist, share it"
          chain={<FlowChain steps={steps('Sp', 'Di')} summary="Paused" isOff />}
          status={<StatusBadge kind="neutral" icon={CirclePause} label="Paused" />}
          meta="Yesterday 18:04 · Succeeded"
          actions={<Switch label="Enable My artist of the moment" />}
        />
      </AreaStack>
    </div>
  ),
};

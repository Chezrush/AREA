import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { LoaderCircle, Unplug } from 'lucide-react-native';
import { View } from 'react-native';
import { AreaCard, AreaStack } from './AreaCard';
import { Button } from './Button';
import { FlowChain } from './FlowChain';
import { StatusBadge } from './StatusBadge';

const meta = {
  title: 'AREA/AreaCard',
  component: AreaCard,
} satisfies Meta<typeof AreaCard>;

export default meta;

const steps = [
  { id: 'gh', mark: 'Gh' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di' },
  { id: 'gm', mark: 'Gm' },
  { id: 'gc', mark: 'Gc' },
  { id: 'td', mark: 'Td' },
];

const noop = () => {};

export const Stack: StoryObj = {
  render: () => (
    <View style={{ width: 390, padding: 16 }}>
      <AreaStack label="My AREAs">
        <AreaCard
          key="live"
          name="Live Twitch"
          needsAction
          status={<StatusBadge kind="bad" icon={Unplug} label="To reconnect" />}
          meta="Failed Monday at 20:15"
          chain={
            <FlowChain
              steps={[
                { id: 'tw', mark: 'Tw' },
                { id: 'di', mark: 'Di' },
              ]}
              summary="Twitch and Discord, disconnected"
              isDisconnected
            />
          }
          callToAction={<Button label="Reconnect Twitch" variant="ink" isFullWidth />}
        />
        <AreaCard
          key="release"
          name="Release announcement"
          onPress={noop}
          status={<StatusBadge kind="live" icon={LoaderCircle} label="Running" />}
          meta="Step 4 of 6 · Gmail"
          chain={<FlowChain steps={steps} summary="Six steps, running Gmail" activeIndex={3} />}
        />
        <AreaCard
          key="triage"
          name="Issue triage"
          tone="curacao"
          onPress={noop}
          meta="GitHub, 12 min ago"
          chain={null}
        />
        <AreaCard
          key="artist"
          name="My artist of the moment"
          tone="litchi"
          isPaused
          meta="Paused"
          chain={<FlowChain steps={steps.slice(0, 3)} summary="Three steps, paused" isOff />}
        />
      </AreaStack>
    </View>
  ),
};

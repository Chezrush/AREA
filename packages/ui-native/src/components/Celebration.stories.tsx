import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck } from 'lucide-react-native';
import { View } from 'react-native';
import { Button } from './Button';
import { Celebration } from './Celebration';
import { FlowChain } from './FlowChain';
import { StatusBadge } from './StatusBadge';

const meta = {
  title: 'AREA/Celebration',
  component: Celebration,
} satisfies Meta<typeof Celebration>;

export default meta;

const steps = [
  { id: 'gh', mark: 'Gh' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di' },
  { id: 'gm', mark: 'Gm' },
  { id: 'gc', mark: 'Gc' },
  { id: 'td', mark: 'Td' },
];

export const Done: StoryObj = {
  render: () => (
    <View style={{ width: 390, height: 844 }}>
      <Celebration
        title="Done."
        description="Release announcement. The 6 steps passed."
        status={<StatusBadge kind="ink" icon={CircleCheck} label="Passed" />}
        chain={<FlowChain steps={steps} summary="Six steps, all passed" size="lg" isRippling />}
        actions={
          <>
            <Button label="Open #announcements" variant="ink" isFullWidth />
            <Button label="Back to my AREAs" variant="line" isFullWidth />
          </>
        }
      />
    </View>
  ),
};

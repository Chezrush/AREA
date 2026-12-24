import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { FlowChain } from './FlowChain';

const meta = {
  title: 'AREA/FlowChain',
  component: FlowChain,
} satisfies Meta<typeof FlowChain>;

export default meta;

const steps = [
  { id: 'gh', mark: 'Gh' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di' },
  { id: 'gm', mark: 'Gm' },
  { id: 'gc', mark: 'Gc' },
  { id: 'td', mark: 'Td' },
];

export const Sizes: StoryObj = {
  render: () => (
    <View style={{ width: 390, gap: 20, padding: 16 }}>
      <FlowChain steps={steps} summary="Running Gmail" activeIndex={3} />
      <FlowChain steps={steps} summary="All passed" size="lg" tone="curacao" />
      <FlowChain steps={steps.slice(0, 3)} summary="Paused" size="sm" isOff />
      <FlowChain steps={steps.slice(0, 2)} summary="Connecting" isDisconnected isConnecting />
    </View>
  ),
};

import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { StepConnector } from './StepConnector';

const meta = {
  title: 'Automation/StepConnector',
  component: StepConnector,
} satisfies Meta<typeof StepConnector>;

export default meta;

export const States: StoryObj = {
  render: () => (
    <View style={{ width: 358, padding: 16 }}>
      <StepConnector />
      <StepConnector isFromTrigger />
      <StepConnector isDone />
      <StepConnector isLive />
      <StepConnector branch="yes" />
      <StepConnector endLabel="End" />
    </View>
  ),
};

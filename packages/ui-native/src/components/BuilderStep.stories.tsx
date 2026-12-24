import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck } from 'lucide-react-native';
import { View } from 'react-native';
import { BuilderStep } from './BuilderStep';
import { ServiceDrop } from './ServiceDrop';
import { StatusBadge } from './StatusBadge';
import { StepConnector } from './StepConnector';

const meta = {
  title: 'Automation/BuilderStep',
  component: BuilderStep,
} satisfies Meta<typeof BuilderStep>;

export default meta;

export const Chain: StoryObj = {
  render: () => (
    <View style={{ width: 390, padding: 16 }}>
      <BuilderStep
        isTrigger
        mark={<ServiceDrop mark="Gh" color="cassis" size="lg" />}
        title="A release is published"
        subtitle="GitHub"
      />
      <StepConnector isFromTrigger />
      <BuilderStep
        mark={<ServiceDrop mark="Di" color="curacao" size="lg" />}
        title="Message in #announcements"
        subtitle="Discord"
        status={<StatusBadge kind="ok" icon={CircleCheck} label="Ready" />}
      />
      <StepConnector />
      <BuilderStep
        mark={<ServiceDrop mark="Gm" color="grenadine" size="lg" />}
        title="Mail to the testers"
        error="Gmail must be reconnected."
      />
    </View>
  ),
};

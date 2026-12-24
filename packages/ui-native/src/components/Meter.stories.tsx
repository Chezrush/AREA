import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Meter } from './Meter';

const meta = {
  title: 'Feedback/Meter',
  component: Meter,
} satisfies Meta<typeof Meter>;

export default meta;

export const Values: StoryObj = {
  render: () => (
    <View style={{ width: 358, gap: 16, padding: 16 }}>
      <Meter label="Runs this month" value={62} />
      <Meter label="Services connected" value={3} max={5} valueLabel="3 of 5" />
    </View>
  ),
};

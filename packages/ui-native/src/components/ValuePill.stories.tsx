import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { ServiceDrop } from './ServiceDrop';
import { ValuePill } from './ValuePill';

const meta = {
  title: 'Forms/ValuePill',
  component: ValuePill,
} satisfies Meta<typeof ValuePill>;

export default meta;

export const Kinds: StoryObj = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      <ValuePill label="Subject" mark={<ServiceDrop mark="Gm" color="grenadine" size="sm" />} />
      <ValuePill label="Author" size="pick" onPress={() => {}} />
      <ValuePill label="Link" error errorLabel="missing value" />
    </View>
  ),
};

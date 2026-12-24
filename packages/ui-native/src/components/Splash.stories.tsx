import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Splash } from './Splash';

const meta = {
  title: 'Identity/Splash',
  component: Splash,
} satisfies Meta<typeof Splash>;

export default meta;

export const FirstLaunch: StoryObj = {
  render: () => (
    <View style={{ width: 390, height: 844 }}>
      <Splash label="AREA" />
    </View>
  ),
};

export const LaterLaunch: StoryObj = {
  render: () => (
    <View style={{ width: 390, height: 844 }}>
      <Splash label="AREA" isShort />
    </View>
  ),
};

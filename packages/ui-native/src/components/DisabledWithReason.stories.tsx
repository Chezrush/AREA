import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Button } from './Button';
import { DisabledWithReason } from './DisabledWithReason';

const meta = { title: 'Forms/DisabledWithReason' } satisfies Meta;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ padding: 16 }}>
      <DisabledWithReason reason="Reconnect Twitch to turn this AREA on.">
        {(reason) => <Button label="Turn on" isDisabled accessibilityHint={reason} />}
      </DisabledWithReason>
    </View>
  ),
};

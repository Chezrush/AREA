import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Text } from './Text';

const meta = {
  title: 'Typography/Text',
  component: Text,
  args: { children: 'Twelve characters at least.' },
} satisfies Meta<typeof Text>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      {(['body', 'strong', 'label', 'caption'] as const).map((variant) => (
        <Text key={variant} {...args} variant={variant} />
      ))}
      {(['muted', 'danger', 'success', 'warning'] as const).map((tone) => (
        <Text key={tone} {...args} tone={tone} />
      ))}
    </View>
  ),
};

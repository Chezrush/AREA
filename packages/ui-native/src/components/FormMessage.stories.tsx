import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { FormMessage } from './FormMessage';

const yourAccountIsConfirmedText = 'Your account is confirmed.';

const meta = {
  title: 'Feedback/FormMessage',
  component: FormMessage,
  args: { children: 'Wrong e-mail or password.' },
} satisfies Meta<typeof FormMessage>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <FormMessage {...args} />
      <FormMessage kind="success">{yourAccountIsConfirmedText}</FormMessage>
    </View>
  ),
};

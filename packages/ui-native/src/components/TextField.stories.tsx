import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { AtSign, Eye, Lock } from 'lucide-react-native';
import { View } from 'react-native';
import { TextField } from './TextField';
import { ToolButton } from './ToolButton';

const meta = {
  title: 'Forms/TextField',
  component: TextField,
  args: { label: 'E-mail' },
} satisfies Meta<typeof TextField>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      <TextField label="E-mail" icon={AtSign} defaultValue="lea@example.org" type="email" />
      <TextField
        label="Password"
        type="password"
        icon={Lock}
        defaultValue="correct horse"
        hint="12 characters at least."
        action={<ToolButton icon={Eye} aria-label="Show the password" />}
      />
      <TextField label="Name" error="Write your name." />
      <TextField label="Message" isMultiline placeholder="Write something" />
      <TextField label="Server" defaultValue="Locked" isDisabled />
    </View>
  ),
};

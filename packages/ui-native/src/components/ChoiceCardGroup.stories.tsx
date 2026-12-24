import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Ban, User, Users } from 'lucide-react-native';
import { View } from 'react-native';
import { ChoiceCardGroup } from './ChoiceCardGroup';

const choices = [
  { id: 'all', title: 'Everyone', description: 'All the accounts.', icon: Users },
  { id: 'one', title: 'One person', description: 'A single account.', icon: User },
  { id: 'none', title: 'No one', description: '', icon: Ban, disabledReason: 'Not allowed here.' },
];

const meta = {
  title: 'Forms/ChoiceCardGroup',
  component: ChoiceCardGroup,
  args: { label: 'Who receives it', choices },
} satisfies Meta<typeof ChoiceCardGroup>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: (args) => (
    <View style={{ gap: 12, padding: 16 }}>
      <ChoiceCardGroup {...args} defaultValue="all" />
    </View>
  ),
};

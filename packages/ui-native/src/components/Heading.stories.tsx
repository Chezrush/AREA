import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import { Heading } from './Heading';

const historyText = 'History';
const todayText = 'Today';
const themeText = 'Theme';
const triageOfIssuesText = 'Triage of issues';

const meta = {
  title: 'Typography/Heading',
  component: Heading,
  args: { children: 'History', level: 1 },
} satisfies Meta<typeof Heading>;

export default meta;

export const Default: StoryObj<typeof meta> = {
  render: () => (
    <View style={{ gap: 12, padding: 16 }}>
      <Heading level={1}>{historyText}</Heading>
      <Heading level={2}>{todayText}</Heading>
      <Heading level={3}>{themeText}</Heading>
      <Heading level={4}>{triageOfIssuesText}</Heading>
    </View>
  ),
};

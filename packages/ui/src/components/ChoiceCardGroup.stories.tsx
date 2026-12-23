import type { Meta, StoryObj } from '@storybook/react-vite';
import { Eye, Hammer, Shield } from 'lucide-react';
import { ChoiceCardGroup } from './ChoiceCardGroup';

const meta: Meta = { title: 'Forms/ChoiceCardGroup' };

export default meta;

const choices = [
  { id: 'viewer', title: 'Viewer', description: 'Sees AREA and runs', icon: Eye },
  { id: 'member', title: 'Member', description: 'Builds and edits AREA', icon: Hammer },
  {
    id: 'admin',
    title: 'Administrator',
    description: 'Manages people',
    icon: Shield,
    disabledReason: 'Only an owner can give this role',
  },
];

export const Default: StoryObj = {
  render: () => (
    <ChoiceCardGroup label="Role" choices={choices} columns={3} defaultValue="member" />
  ),
};

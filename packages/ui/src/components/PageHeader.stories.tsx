import type { Meta, StoryObj } from '@storybook/react-vite';
import { Plus, UserPlus } from 'lucide-react';
import { Avatar } from './Avatar';
import { Button } from './Button';
import { PageHeader } from './PageHeader';

const meta: Meta = { title: 'Structure/PageHeader' };

export default meta;

export const Page: StoryObj = {
  render: () => (
    <PageHeader
      title="My services"
      intro="The accounts AREA uses for you, and what it may do with them."
      actions={<Button size="sm" icon={Plus} label="Add a service" />}
    />
  ),
};

export const Team: StoryObj = {
  render: () => (
    <PageHeader
      size="page"
      back={{ href: '#spaces', label: 'Spaces' }}
      leading={<Avatar initials="SL" color="curacao" size="xl" shape="team" />}
      overline="Team"
      title="Studio Léa"
      meta="8 members · you are the owner"
      actions={<Button size="sm" variant="soft" icon={UserPlus} label="Invite" />}
    />
  ),
};

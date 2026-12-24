import type { Meta, StoryObj } from '@storybook/react-vite';
import { User, Users } from 'lucide-react';
import { CommandPalette } from './CommandPalette';
import { Kbd } from './Kbd';

const meta: Meta = { title: 'Overlays/CommandPalette' };

export default meta;

export const NothingFound: StoryObj = {
  render: () => (
    <CommandPalette
      isOpen
      onOpenChange={() => {}}
      label="Search the back-office"
      query="zzq"
      onQueryChange={() => {}}
      onSelect={() => {}}
      emptyLabel="Nothing matches “zzq”"
      emptyDetail="The search covers users, AREAs, runs, screens and actions."
      closeKey="Esc"
      closeLabel="Close"
      groups={[]}
    />
  ),
};

export const Default: StoryObj = {
  render: () => (
    <CommandPalette
      isOpen
      onOpenChange={() => {}}
      label="Search the back-office"
      query="lé"
      onQueryChange={() => {}}
      onSelect={() => {}}
      emptyLabel="Nothing found"
      closeKey="Esc"
      closeLabel="Close"
      footer={
        <span>
          <Kbd>Enter</Kbd> open
        </span>
      }
      groups={[
        {
          label: 'Users',
          commands: [
            { id: 'lea', title: 'Léa Martin', detail: 'lea@example.com', icon: User },
            { id: 'leo', title: 'Léandre Roy', icon: User },
          ],
        },
        {
          label: 'Screens',
          commands: [{ id: 'users', title: 'Users', icon: Users, keys: ['G', 'U'] }],
        },
      ]}
    />
  ),
};

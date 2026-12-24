import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { SpaceSwitcher } from './SpaceSwitcher';

const meta: Meta = { title: 'Navigation/SpaceSwitcher' };

export default meta;

const spaces = [
  { id: 'me', name: 'My space', detail: '4 AREAs', initials: 'LM' },
  {
    id: 'sl',
    name: 'Studio Léa',
    detail: 'Owner · 14 AREAs',
    initials: 'SL',
    color: 'curacao' as const,
    isTeam: true,
  },
  {
    id: 'ac',
    name: 'Cinema club',
    detail: 'Reader · 3 AREAs',
    initials: 'AC',
    color: 'pistache' as const,
    isTeam: true,
  },
];

function Switcher({ isCompact }: { isCompact?: boolean }) {
  const [current, setCurrent] = useState('sl');
  return (
    <div className="w-[240px]">
      <SpaceSwitcher
        label="Change space"
        personalLabel="Personal"
        teamsLabel="Teams"
        createLabel="Create a team"
        onCreate={() => {}}
        spaces={spaces}
        current={current}
        onSelect={setCurrent}
        {...(isCompact && { isCompact })}
      />
    </div>
  );
}

export const Card: StoryObj = { render: () => <Switcher /> };
export const Pill: StoryObj = { render: () => <Switcher isCompact /> };

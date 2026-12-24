import type { Meta, StoryObj } from '@storybook/react-vite';
import { ClipboardCheck, History, Layers, Plug, Settings, Store } from 'lucide-react';
import { Logo } from './Logo';
import { SideNav } from './SideNav';
import { SpaceSwitcher } from './SpaceSwitcher';

const meta: Meta = { title: 'Structure/SideNav' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <SideNav
      label="Main"
      header={<Logo />}
      current="areas"
      items={[
        { id: 'areas', label: 'My AREA', icon: Layers, href: '#areas' },
        { id: 'runs', label: 'Runs', icon: History, href: '#runs' },
        { id: 'reviews', label: 'Reviews', icon: ClipboardCheck, href: '#reviews', count: 2 },
        { id: 'store', label: 'Store', icon: Store, href: '#store' },
        { id: 'services', label: 'Services', icon: Plug, href: '#services' },
      ]}
      secondaryItems={[{ id: 'settings', label: 'Settings', icon: Settings, href: '#settings' }]}
      account={{
        name: 'Ada Lovelace',
        detail: 'ada@example.org',
        initials: 'AL',
        href: '#account',
      }}
    />
  ),
};

export const WithSpaces: StoryObj = {
  render: () => (
    <SideNav
      label="Main"
      header={<Logo />}
      switcher={
        <SpaceSwitcher
          isAdaptive
          label="Change space"
          personalLabel="Personal"
          teamsLabel="Teams"
          current="studio"
          onSelect={() => {}}
          spaces={[
            { id: 'me', name: 'My space', detail: '4 AREA', initials: 'LM' },
            {
              id: 'studio',
              name: 'Studio Léa',
              detail: 'Team · 8 members',
              initials: 'SL',
              color: 'curacao',
              isTeam: true,
            },
          ]}
        />
      }
      items={[
        { id: 'areas', label: 'My AREA', icon: Layers, href: '#areas' },
        { id: 'runs', label: 'Runs', icon: History, href: '#runs' },
      ]}
      account={{ name: 'Ada Lovelace', initials: 'AL', href: '#account' }}
    />
  ),
};

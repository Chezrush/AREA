import type { Meta, StoryObj } from '@storybook/react-vite';
import { History, Plug, Zap } from 'lucide-react';
import { Logo } from './Logo';
import { SideNav } from './SideNav';

const meta: Meta = { title: 'Structure/SideNav' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <SideNav
      label="Main"
      header={<Logo />}
      current="areas"
      items={[
        { id: 'areas', label: 'My AREA', icon: Zap, href: '#areas' },
        { id: 'services', label: 'Services', icon: Plug, href: '#services', count: 2 },
        { id: 'runs', label: 'Runs', icon: History, href: '#runs' },
      ]}
    />
  ),
};

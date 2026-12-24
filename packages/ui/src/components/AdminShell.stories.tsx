import type { Meta, StoryObj } from '@storybook/react-vite';
import { Gauge, Stamp, Users } from 'lucide-react';
import { AdminShell } from './AdminShell';
import { Logo } from './Logo';

const props = {
  environment: { env: 'production' as const, label: 'Production' },
  brand: (
    <a href="/">
      <Logo />
    </a>
  ),
  brandTag: 'Admin',
  navLabel: 'Back-office',
  current: 'users',
  groups: [
    {
      label: 'Pilot',
      items: [
        { id: 'overview', label: 'Overview', icon: Gauge, href: '/' },
        { id: 'approvals', label: 'Approvals', icon: Stamp, href: '/approvals', count: 3 },
      ],
    },
    { label: 'Clients', items: [{ id: 'users', label: 'Users', icon: Users, href: '/users' }] },
    {
      label: 'Links',
      items: [],
      sections: [
        {
          label: 'Monitoring',
          items: [
            {
              id: 'grafana',
              label: 'Grafana',
              icon: Gauge,
              href: 'https://grafana.example',
              newTabLabel: 'new tab',
            },
          ],
        },
      ],
    },
  ],
  externalLink: { label: 'Open the app', href: '/app', newTabLabel: 'new tab' },
  account: {
    name: 'Camille Roux',
    detail: 'Administrator',
    initials: 'CR',
    signOutLabel: 'Sign out',
    onSignOut: () => {},
  },
  menuLabel: 'Menu',
  closeMenuLabel: 'Close the menu',
};

const meta: Meta = { title: 'Back-office/AdminShell' };

export default meta;

export const Default: StoryObj = {
  render: () => (
    <AdminShell {...props} search={{ label: 'Search', shortcut: '⌘ K', onPress: () => {} }}>
      <h1 className="poster-admin">Users</h1>
    </AdminShell>
  ),
};

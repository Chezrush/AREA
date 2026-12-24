import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Gauge, Stamp, Users } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AdminShell } from './AdminShell';

const props = {
  environment: { env: 'production' as const, label: 'Production' },
  brand: <a href="/">AREA</a>,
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

afterEach(cleanup);

describe('AdminShell', () => {
  const show = (onSearch = () => {}) =>
    render(
      <AdminShell {...props} search={{ label: 'Search', onPress: onSearch }}>
        Page
      </AdminShell>,
    );

  it('names the environment, the page shown and the count to act on', () => {
    show();
    expect(screen.getByText('Production')).toBeDefined();
    expect(screen.getByRole('navigation', { name: 'Back-office' })).toBeDefined();
    expect(screen.getByRole('link', { name: 'Users' }).getAttribute('aria-current')).toBe('page');
    expect(screen.getByRole('link', { name: /Approvals/ }).textContent).toContain('3');
    expect(screen.getByRole('main').textContent).toBe('Page');
  });

  it('lists outside pages under smaller headings, opened in a new tab', () => {
    show();
    expect(screen.getByRole('list', { name: 'Monitoring' })).toBeDefined();
    const link = screen.getByRole('link', { name: /Grafana.*new tab/ });
    expect(link.getAttribute('target')).toBe('_blank');
  });

  it('opens and closes the menu of a narrow screen', async () => {
    show();
    await userEvent.click(screen.getByRole('button', { name: 'Menu' }));
    const close = screen.getByRole('button', { name: 'Close the menu' });
    expect(close.getAttribute('aria-expanded')).toBe('true');
    await userEvent.click(close);
    expect(screen.getByRole('button', { name: 'Menu' }).getAttribute('aria-expanded')).toBe(
      'false',
    );
  });

  it('opens the search', async () => {
    const onSearch = vi.fn();
    show(onSearch);
    const [first] = screen.getAllByRole('button', { name: 'Search' });
    if (first) await userEvent.click(first);
    expect(onSearch).toHaveBeenCalledOnce();
  });
});

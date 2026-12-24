import { cleanup, render, screen } from '@testing-library/react';
import { House } from 'lucide-react';
import { afterEach, describe, expect, it } from 'vitest';
import { SideNav } from './SideNav';

afterEach(cleanup);

describe('SideNav', () => {
  it('marks the current page', () => {
    render(
      <SideNav
        label="Main"
        current="home"
        items={[
          { id: 'home', label: 'My AREA', icon: House, href: '/' },
          { id: 'runs', label: 'Runs', icon: House, href: '/runs' },
        ]}
      />,
    );
    expect(screen.getByRole('link', { name: 'My AREA' }).getAttribute('aria-current')).toBe('page');
    expect(screen.getByRole('link', { name: 'Runs' }).hasAttribute('aria-current')).toBe(false);
  });

  it('keeps the secondary links and the account out of the main navigation', () => {
    render(
      <SideNav
        label="Main"
        items={[]}
        secondaryItems={[{ id: 'settings', label: 'Settings', icon: House, href: '/settings' }]}
        account={{ name: 'Ada', initials: 'A', href: '/me' }}
      />,
    );
    const nav = screen.getByRole('navigation', { name: 'Main' });
    for (const name of ['Settings', 'Ada']) {
      expect(nav.contains(screen.getByRole('link', { name }))).toBe(false);
    }
  });

  it('puts the switcher of spaces before the main navigation', () => {
    render(<SideNav label="Main" items={[]} switcher={<button type="button">Studio</button>} />);
    const nav = screen.getByRole('navigation', { name: 'Main' });
    const button = screen.getByRole('button', { name: 'Studio' });
    expect(button.compareDocumentPosition(nav)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  });

  it('marks the account on its own page', () => {
    render(
      <SideNav
        label="Main"
        items={[]}
        account={{ name: 'Ada', initials: 'A', href: '/me', isCurrent: true }}
      />,
    );
    expect(screen.getByRole('link', { name: /Ada/ }).getAttribute('aria-current')).toBe('page');
  });
});

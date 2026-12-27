import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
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

  it('tells a page inside a section from the page of that section', () => {
    render(
      <SideNav
        label="Main"
        current="home"
        isInside
        items={[{ id: 'home', label: 'My AREA', icon: House, href: '/' }]}
      />,
    );
    expect(screen.getByRole('link', { name: 'My AREA' }).getAttribute('aria-current')).toBe('true');
  });

  it('opens the panel of the account, and gives focus back when it closes', async () => {
    render(
      <SideNav
        label="Main"
        items={[]}
        account={{
          name: 'Ada',
          initials: 'A',
          panel: (close) => (
            <button type="button" onClick={close}>
              Done
            </button>
          ),
        }}
      />,
    );
    const account = screen.getByRole('button', { name: 'Ada' });
    await userEvent.click(account);
    expect(screen.getByRole('dialog', { name: 'Ada' })).toBeDefined();
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(account));
  });
});

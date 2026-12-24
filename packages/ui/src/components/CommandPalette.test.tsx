import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { User, Users } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { CommandPalette } from './CommandPalette';
import { Kbd } from './Kbd';

afterEach(cleanup);

describe('CommandPalette', () => {
  it('is browsed with the arrows while the search keeps the focus', async () => {
    const onSelect = vi.fn();
    render(
      <CommandPalette
        isOpen
        onOpenChange={() => {}}
        label="Search the back-office"
        query="lé"
        onQueryChange={() => {}}
        onSelect={onSelect}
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
      />,
    );
    const search = screen.getByRole('searchbox', { name: 'Search the back-office' });
    expect(document.activeElement).toBe(search);
    expect(screen.getByRole('group', { name: 'Users' })).toBeDefined();
    await userEvent.keyboard('{ArrowDown}');
    // The focus stays in the field: the result it points at is only marked.
    expect(document.querySelector('[data-focused]')?.getAttribute('role')).toBe('menuitem');
    await userEvent.keyboard('{Enter}');
    expect(document.activeElement).toBe(search);
    expect(onSelect).toHaveBeenCalledOnce();
  });

  it('says what the search covers when nothing matches', () => {
    render(
      <CommandPalette
        isOpen
        onOpenChange={() => {}}
        label="Search"
        query="zzq"
        onQueryChange={() => {}}
        onSelect={() => {}}
        emptyLabel="Nothing found"
        emptyDetail="Users and AREAs are searched."
        closeKey="Esc"
        closeLabel="Close"
        groups={[]}
      />,
    );
    expect(screen.getByText('Nothing found')).toBeDefined();
    expect(screen.getByText('Users and AREAs are searched.')).toBeDefined();
  });

  it('closes on the first Escape, even with a query', async () => {
    const onOpenChange = vi.fn();
    const onQueryChange = vi.fn();
    render(
      <CommandPalette
        isOpen
        onOpenChange={onOpenChange}
        label="Search"
        query="lea"
        onQueryChange={onQueryChange}
        onSelect={() => {}}
        emptyLabel="Nothing found"
        closeKey="Esc"
        closeLabel="Close"
        groups={[]}
      />,
    );
    await userEvent.keyboard('{Escape}');
    expect(onOpenChange).toHaveBeenCalledExactlyOnceWith(false);
    expect(onQueryChange).not.toHaveBeenCalled();
  });

  it('makes a result with an address a link, opened with Enter', async () => {
    const onSelect = vi.fn();
    render(
      <CommandPalette
        isOpen
        onOpenChange={() => {}}
        label="Search"
        query="users"
        onQueryChange={() => {}}
        onSelect={onSelect}
        emptyLabel="Nothing found"
        closeKey="Esc"
        closeLabel="Close"
        groups={[
          {
            label: 'Screens',
            commands: [{ id: 'users', title: 'Users', icon: Users, href: '#/users' }],
          },
        ]}
      />,
    );
    expect(screen.getByRole('menuitem', { name: 'Users' }).getAttribute('href')).toBe('#/users');
    await userEvent.keyboard('{ArrowDown}{Enter}');
    expect(onSelect).toHaveBeenCalledWith('users');
  });
});

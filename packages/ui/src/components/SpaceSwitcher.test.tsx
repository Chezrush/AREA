import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SpaceSwitcher } from './SpaceSwitcher';

afterEach(cleanup);

describe('SpaceSwitcher', () => {
  const spaces = [
    { id: 'me', name: 'My space', detail: '4', initials: 'LM' },
    { id: 'sl', name: 'Studio', detail: '14', initials: 'SL', isTeam: true },
  ];

  const show = (onSelect = vi.fn(), onCreate = vi.fn()) =>
    render(
      <SpaceSwitcher
        label="Change space"
        personalLabel="Personal"
        teamsLabel="Teams"
        createLabel="Create a team"
        spaces={spaces}
        current="sl"
        onSelect={onSelect}
        onCreate={onCreate}
      />,
    );

  it('names the current space and selects another', async () => {
    const onSelect = vi.fn();
    show(onSelect);
    await userEvent.click(screen.getByRole('button', { name: /Change space:.*Studio.*14/ }));
    expect(screen.getByRole('menuitemradio', { name: /Studio/ }).getAttribute('aria-checked')).toBe(
      'true',
    );
    await userEvent.click(screen.getByRole('menuitemradio', { name: /My space/ }));
    expect(onSelect).toHaveBeenCalledExactlyOnceWith('me');
  });

  it('offers to create a team', async () => {
    const onCreate = vi.fn();
    const onSelect = vi.fn();
    show(onSelect, onCreate);
    await userEvent.click(screen.getByRole('button'));
    await userEvent.click(screen.getByRole('menuitem', { name: 'Create a team' }));
    expect(onCreate).toHaveBeenCalledOnce();
    expect(onSelect).not.toHaveBeenCalled();
  });

  it('writes the summary of a space on the button, and its detail in the list', async () => {
    render(
      <SpaceSwitcher
        label="Change space"
        personalLabel="Personal"
        teamsLabel="Teams"
        spaces={[
          { id: 'sl', name: 'Studio', detail: 'Owner', summary: '8 members', initials: 'SL' },
        ]}
        current="sl"
        onSelect={vi.fn()}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: /8 members/ }));
    expect(screen.getByRole('menuitemradio', { name: /Owner/ })).toBeDefined();
  });
});

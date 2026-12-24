import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Users } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ChoiceCardGroup } from './ChoiceCardGroup';

afterEach(cleanup);

const choices = [
  { id: 'member', title: 'Member', description: 'Builds AREA', icon: Users },
  {
    id: 'owner',
    title: 'Owner',
    description: 'All',
    icon: Users,
    disabledReason: 'One owner only',
  },
];

describe('ChoiceCardGroup', () => {
  it('refuses a disabled card and shows why', async () => {
    const onChange = vi.fn();
    render(<ChoiceCardGroup label="Role" choices={choices} onChange={onChange} />);
    await userEvent.click(screen.getByRole('radio', { name: 'Owner' }));
    expect(onChange).not.toHaveBeenCalled();
    const described = (name: string) => {
      const ids = screen.getByRole('radio', { name }).getAttribute('aria-describedby') ?? '';
      return ids.split(' ').map((id) => document.getElementById(id)?.textContent);
    };
    expect(described('Member')).toContain('Builds AREA');
    expect(described('Owner')).toContain('One owner only');
    await userEvent.click(screen.getByRole('radio', { name: 'Member' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('member');
  });

  it('says why a choice cannot be made', () => {
    render(
      <ChoiceCardGroup
        label="Access"
        choices={[
          {
            id: 'a',
            title: 'Admin',
            description: 'All',
            icon: Users,
            disabledReason: 'Owner only',
          },
        ]}
      />,
    );
    const radio = screen.getByRole('radio', { name: 'Admin' });
    expect(radio.hasAttribute('disabled')).toBe(true);
    const id = radio.getAttribute('aria-describedby') ?? '';
    expect(document.getElementById(id)?.textContent).toBe('Owner only');
  });
});

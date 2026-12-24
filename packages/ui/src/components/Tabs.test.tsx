import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Tabs } from './Tabs';

afterEach(cleanup);

describe('Tabs', () => {
  it('shows the panel of the chosen tab', async () => {
    const onChange = vi.fn();
    render(
      <Tabs
        label="Views"
        onChange={onChange}
        items={[
          { id: 'mine', label: 'Mine', content: 'My runs' },
          { id: 'team', label: 'Team', content: 'Team runs' },
        ]}
      />,
    );
    await userEvent.click(screen.getByRole('tab', { name: 'Team' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('team');
    expect(screen.getByRole('tabpanel').textContent).toBe('Team runs');
  });

  it('has a pill look with the same behaviour', () => {
    render(<Tabs label="Views" variant="pills" items={[{ id: 'a', label: 'A', content: 'Aa' }]} />);
    expect(screen.getByRole('tab', { name: 'A' }).getAttribute('aria-selected')).toBe('true');
  });
});

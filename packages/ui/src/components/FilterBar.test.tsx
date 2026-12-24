import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { CircleAlert } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { FilterBar, FilterSelect, FilterToggle } from './FilterBar';

afterEach(cleanup);

describe('FilterBar', () => {
  const options = [
    { id: 'all', label: 'All' },
    { id: 'support', label: 'Support' },
  ];

  it('writes the value on the filter and reports another one', async () => {
    const onChange = vi.fn();
    render(<FilterSelect label="Role" options={options} value="all" onChange={onChange} />);
    const button = screen.getByRole('button', { name: /^Role:\s*All$/ });
    expect(button.textContent).toBe('Role:All');
    await userEvent.click(button);
    await userEvent.click(screen.getByRole('option', { name: 'Support' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('support');
  });

  it('toggles a filter in a named group', async () => {
    const onChange = vi.fn();
    render(
      <FilterBar label="Filters">
        <FilterToggle label="In error" icon={CircleAlert} isSelected={false} onChange={onChange} />
      </FilterBar>,
    );
    expect(screen.getByRole('group', { name: 'Filters' })).toBeDefined();
    const toggle = screen.getByRole('button', { name: 'In error', pressed: false });
    await userEvent.click(toggle);
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });
});

import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Combobox } from './Combobox';

afterEach(cleanup);

const options = [
  { id: 'gmail', label: 'Gmail' },
  { id: 'discord', label: 'Discord' },
];

describe('Combobox', () => {
  const view = (onChange = vi.fn()) =>
    render(
      <Combobox
        label="Service"
        openLabel="Show services"
        emptyLabel="No service"
        options={options}
        onChange={onChange}
      />,
    );

  it('filters on what is typed', async () => {
    const onChange = vi.fn();
    view(onChange);
    await userEvent.type(screen.getByRole('combobox', { name: 'Service' }), 'dis');
    expect(screen.queryByRole('option', { name: 'Gmail' })).toBeNull();
    await userEvent.click(screen.getByRole('option', { name: 'Discord' }));
    expect(onChange).toHaveBeenLastCalledWith('discord');
  });

  it('says when nothing matches', async () => {
    view();
    await userEvent.type(screen.getByRole('combobox', { name: 'Service' }), 'zzz');
    expect(screen.getByText('No service')).toBeDefined();
  });
});

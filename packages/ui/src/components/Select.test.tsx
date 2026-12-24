import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Select } from './Select';

afterEach(cleanup);

const options = [
  { id: 'fr', label: 'Français' },
  { id: 'en', label: 'English' },
];

describe('Select', () => {
  it('reports the chosen id', async () => {
    const onChange = vi.fn();
    render(<Select label="Language" placeholder="Choose" options={options} onChange={onChange} />);
    await userEvent.click(screen.getByRole('button', { name: /Language/ }));
    await userEvent.click(screen.getByRole('option', { name: 'English' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('en');
  });

  it('stays named when its label is not shown', () => {
    render(
      <Select label="Language" isLabelVisible={false} placeholder="Choose" options={options} />,
    );
    expect(screen.getByRole('button', { name: /Language/ })).toBeDefined();
  });
});

import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { RadioGroup } from './RadioGroup';

afterEach(cleanup);

const options = [
  { id: 'all', label: 'Everything' },
  { id: 'fail', label: 'Failures only' },
];

describe('RadioGroup', () => {
  it('reports the chosen id', async () => {
    const onChange = vi.fn();
    render(<RadioGroup label="Notify me" options={options} onChange={onChange} />);
    await userEvent.click(screen.getByRole('radio', { name: 'Failures only' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('fail');
    expect(screen.getByRole('radiogroup', { name: 'Notify me' })).toBeDefined();
  });
});

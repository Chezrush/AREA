import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { SegmentedControl } from './SegmentedControl';

afterEach(cleanup);

describe('SegmentedControl', () => {
  const options = [
    { id: 'all', label: 'All' },
    { id: 'failed', label: 'Failed' },
  ];

  it('always keeps one choice', async () => {
    const onChange = vi.fn();
    render(
      <SegmentedControl label="Runs" options={options} selected={['all']} onChange={onChange} />,
    );
    await userEvent.click(screen.getByRole('radio', { name: 'All' }));
    expect(onChange).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('radio', { name: 'Failed' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(['failed']);
  });

  it('adds filters when several are allowed', async () => {
    const onChange = vi.fn();
    render(
      <SegmentedControl
        label="Filters"
        options={options}
        selected={['all']}
        onChange={onChange}
        isMultiple
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Failed' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(['all', 'failed']);
  });

  it('names the group the same way when the label is written', () => {
    render(
      <SegmentedControl
        label="Runs"
        isLabelVisible
        options={options}
        selected={['all']}
        onChange={() => {}}
      />,
    );
    expect(screen.getByRole('radiogroup', { name: 'Runs' })).toBeDefined();
    expect(screen.getByText('Runs').className).not.toContain('sr-only');
  });
});

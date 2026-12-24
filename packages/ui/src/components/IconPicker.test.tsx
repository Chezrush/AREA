import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Bug, ChartLine } from 'lucide-react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { IconPicker } from './IconPicker';

afterEach(cleanup);

describe('IconPicker', () => {
  it('is a choice among named icons', async () => {
    const onChange = vi.fn();
    render(
      <IconPicker
        label="Icon"
        defaultValue="chart"
        choices={[
          { id: 'chart', label: 'Chart', icon: ChartLine },
          { id: 'bug', label: 'Bug', icon: Bug },
        ]}
        onChange={onChange}
      />,
    );
    await userEvent.click(screen.getByRole('radio', { name: 'Bug' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('bug');
  });
});

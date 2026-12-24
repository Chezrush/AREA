import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { PreferenceGrid } from './PreferenceGrid';

afterEach(cleanup);

describe('PreferenceGrid', () => {
  it('names each switch after its line and column, and reports a change', async () => {
    const onChange = vi.fn();
    render(
      <PreferenceGrid
        label="Notifications"
        rowHeading="When"
        columns={[{ id: 'mail', label: 'E-mail' }]}
        rows={[{ id: 'failed', title: 'An AREA fails' }]}
        isOn={() => true}
        onChange={onChange}
        switchLabel={(row, column) => `${row.title}, ${column.label}`}
      />,
    );
    expect(screen.getByRole('table', { name: 'Notifications' })).toBeDefined();
    await userEvent.click(screen.getByRole('switch', { name: 'An AREA fails, E-mail' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith('failed', 'mail', false);
  });
});

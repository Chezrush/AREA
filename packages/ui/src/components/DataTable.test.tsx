import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { DataTable, type DataTableProps } from './DataTable';

afterEach(cleanup);

describe('DataTable', () => {
  const props: DataTableProps = {
    label: 'Runs',
    emptyLabel: 'No run',
    columns: [{ key: 'name', label: 'Name', isSortable: true }],
    rows: [{ id: '1', cells: { name: 'Digest' } }],
  };

  it('asks its parent to sort', async () => {
    const onSortChange = vi.fn();
    render(<DataTable {...props} onSortChange={onSortChange} />);
    await userEvent.click(screen.getByRole('columnheader', { name: 'Name' }));
    expect(onSortChange).toHaveBeenCalledExactlyOnceWith({ key: 'name', direction: 'ascending' });
  });

  it('ticks every row at once', async () => {
    const onChange = vi.fn();
    render(
      <DataTable
        {...props}
        selection={{ selected: [], onChange, rowLabel: 'Select row', allLabel: 'Select all' }}
      />,
    );
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(['1']);
  });

  it('says it is empty, and hides the table while loading', () => {
    const { rerender } = render(<DataTable {...props} rows={[]} />);
    expect(screen.getByText('No run')).toBeDefined();
    rerender(<DataTable {...props} isLoading />);
    // Rows already there stay while they are refreshed.
    expect(screen.getByRole('grid')).toBeDefined();
    rerender(<DataTable {...props} rows={[]} isLoading />);
    expect(screen.queryByRole('grid')).toBeNull();
  });
});

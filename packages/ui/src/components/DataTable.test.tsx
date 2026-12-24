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
    rerender(<DataTable {...props} rows={[]} isLoading loadingLabel="Loading…" />);
    expect(screen.queryByRole('grid')).toBeNull();
    expect(screen.getByRole('status').textContent).toBe('Loading…');
  });

  it('keeps the ticks of the other pages when all or none are asked', async () => {
    const onChange = vi.fn();
    const selection = { onChange, rowLabel: 'Select row', allLabel: 'Select all' };
    const { rerender } = render(
      <DataTable {...props} selection={{ ...selection, selected: ['9'] }} />,
    );
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }));
    expect(onChange).toHaveBeenLastCalledWith(['9', '1']);
    rerender(<DataTable {...props} selection={{ ...selection, selected: ['9', '1'] }} />);
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }));
    expect(onChange).toHaveBeenLastCalledWith(['9']);
  });

  it('leaves a column out of a narrow window', () => {
    vi.stubGlobal('matchMedia', (query: string) => ({
      matches: query.includes('639'),
      addEventListener: () => {},
      removeEventListener: () => {},
    }));
    render(
      <DataTable
        {...props}
        columns={[...props.columns, { key: 'owner', label: 'Owner', isHiddenOnSmall: true }]}
      />,
    );
    expect(screen.queryByRole('columnheader', { name: 'Owner' })).toBeNull();
    expect(screen.getByRole('columnheader', { name: 'Name' })).toBeDefined();
    vi.unstubAllGlobals();
  });
});

describe('DataTable rows that open', () => {
  it('moves with J and K and opens with Enter', async () => {
    const onRowAction = vi.fn();
    render(
      <DataTable
        label="Users"
        emptyLabel="Nobody"
        columns={[{ key: 'name', label: 'Name' }]}
        rows={[
          { id: 'a', cells: { name: 'Ada' } },
          { id: 'b', cells: { name: 'Bob' } },
        ]}
        onRowAction={onRowAction}
      />,
    );
    // The keys only work with the focus in the table.
    screen.getAllByRole('row')[1]?.focus();
    await userEvent.keyboard('jk');
    expect(document.activeElement?.textContent).toBe('Ada');
    await userEvent.keyboard('j{Enter}');
    expect(onRowAction).toHaveBeenCalledWith('b');
  });
});

describe('DataTable current row', () => {
  it('reads that the row is the one shown', () => {
    render(
      <DataTable
        label="Runs"
        emptyLabel="No run"
        columns={[{ key: 'name', label: 'Name' }]}
        rows={[{ id: 'a', cells: { name: 'Digest' } }]}
        current={{ id: 'a', label: 'shown' }}
      />,
    );
    expect(screen.getByRole('rowheader', { name: 'Digest, shown' })).toBeDefined();
  });
});

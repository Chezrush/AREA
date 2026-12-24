import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { DataTable } from './DataTable';

afterEach(cleanup);

describe('DataTable single letter keys', () => {
  it('ignores J and K while the focus is outside the table', () => {
    render(
      <DataTable
        label="Runs"
        columns={[{ key: 'name', label: 'Name' }]}
        rows={[{ id: 'a', cells: { name: 'Alpha' } }]}
        emptyLabel="None"
        onRowAction={vi.fn()}
      />,
    );
    fireEvent.keyDown(document.body, { key: 'j' });
    expect(document.activeElement).toBe(document.body);
    expect(screen.getByRole('row', { name: /Alpha/ })).toBeTruthy();
  });
});

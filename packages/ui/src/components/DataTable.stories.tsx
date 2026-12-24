import type { Meta, StoryObj } from '@storybook/react-vite';
import { useState } from 'react';
import { DataTable } from './DataTable';

const meta: Meta = { title: 'Structure/DataTable' };

export default meta;

const columns = [
  { key: 'name', label: 'AREA', isSortable: true },
  { key: 'runs', label: 'Runs', align: 'end' as const },
];
const rows = [
  { id: '1', cells: { name: 'Daily digest', runs: 42 } },
  { id: '2', cells: { name: 'New release', runs: 7 } },
];

function Selectable() {
  const [selected, setSelected] = useState<string[]>([]);
  return (
    <DataTable
      label="AREA"
      emptyLabel="No AREA"
      columns={columns}
      rows={rows}
      selection={{ selected, onChange: setSelected, rowLabel: 'Select', allLabel: 'Select all' }}
    />
  );
}

export const WithSelection: StoryObj = { render: () => <Selectable /> };

export const LoadingAndEmpty: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <DataTable
        label="Loading"
        emptyLabel="No AREA"
        columns={columns}
        rows={[]}
        isLoading
        loadingLabel="Loading…"
      />
      <DataTable label="Empty" emptyLabel="No AREA" columns={columns} rows={[]} />
    </div>
  ),
};

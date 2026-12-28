import { DataTable, Panel } from '@area/ui';
import type { ReactNode } from 'react';

interface StatsTableProps {
  title: string;
  /** Headings of the columns, the one that names the rows first. */
  columns: string[];
  rows: { key: string; name: ReactNode; textValue?: string; values: number[] }[];
}

/** A titled table of counts. */
export function StatsTable({ title, columns, rows }: StatsTableProps) {
  return (
    <Panel title={title} isBare>
      <DataTable
        label={title}
        emptyLabel=""
        columns={columns.map((label, index) => ({
          key: String(index),
          label,
          align: index === 0 ? 'start' : 'end',
        }))}
        rows={rows.map(({ key, name, textValue, values }) => ({
          id: key,
          ...(textValue !== undefined && { textValue }),
          cells: Object.fromEntries([name, ...values].map((cell, index) => [index, cell])),
        }))}
      />
    </Panel>
  );
}

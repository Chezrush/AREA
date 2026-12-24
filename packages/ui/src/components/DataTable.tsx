import { ArrowDown, ArrowUp, Check, Minus } from 'lucide-react';
import type { ReactNode } from 'react';
import {
  Cell,
  Checkbox,
  Column,
  Row,
  type SortDescriptor,
  Table,
  TableBody,
  TableHeader,
} from 'react-aria-components';
import { Icon } from './Icon';
import { Skeleton } from './Skeleton';

/** One column of a {@link DataTable}. */
export interface DataColumn {
  key: string;
  label: string;
  isSortable?: boolean;
  align?: 'start' | 'end';
}

/** One row of a {@link DataTable}. */
export interface DataRow {
  id: string;
  cells: Readonly<Record<string, ReactNode>>;
}

/** The sort of a {@link DataTable}. */
export interface Sort {
  key: string;
  direction: SortDescriptor['direction'];
}

/** Rows that can be ticked. */
export interface Selection {
  selected: readonly string[];
  onChange: (selected: string[]) => void;
  /** Name of the box of a row, and of the box that ticks all rows. */
  rowLabel: string;
  allLabel: string;
}

/** Props of {@link DataTable}. The first column names the row. */
export interface DataTableProps {
  label: string;
  columns: readonly DataColumn[];
  rows: readonly DataRow[];
  /** Shown when there is no row. */
  emptyLabel: string;
  isLoading?: boolean;
  sort?: Sort;
  /** The parent sorts the rows. */
  onSortChange?: (sort: Sort) => void;
  selection?: Selection;
}

const cell = 'px-4 py-3 align-middle';

function Tick({ label }: { label: string }) {
  return (
    <Checkbox
      slot="selection"
      aria-label={label}
      className="group flex size-target cursor-pointer items-center justify-center"
    >
      {({ isSelected, isIndeterminate }) => (
        <span className="flex size-5 items-center justify-center rounded-chip border-2 border-edge group-selected:border-ink group-selected:bg-ink group-selected:text-ground group-indeterminate:border-ink group-indeterminate:bg-ink group-indeterminate:text-ground group-focus-visible:outline-3 group-focus-visible:outline-accent">
          {isIndeterminate ? (
            <Icon icon={Minus} size="sm" />
          ) : (
            isSelected && <Icon icon={Check} size="sm" />
          )}
        </span>
      )}
    </Checkbox>
  );
}

/** Records compared column by column. */
export function DataTable({
  label,
  columns,
  rows,
  emptyLabel,
  isLoading = false,
  sort,
  onSortChange,
  selection,
}: DataTableProps) {
  return (
    <div aria-busy={isLoading} className="w-full overflow-x-auto rounded-card bg-surface text-ink">
      {/* The table stays while rows are refreshed, so keyboard focus is not lost. */}
      {isLoading && rows.length === 0 ? (
        <div className="p-4">
          <Skeleton rows={3} height="row" />
        </div>
      ) : (
        <Table
          aria-label={label}
          selectionMode={selection ? 'multiple' : 'none'}
          {...(selection && {
            selectedKeys: [...selection.selected],
            onSelectionChange: (keys) =>
              selection.onChange(
                keys === 'all' ? rows.map((row) => row.id) : [...keys].map(String),
              ),
          })}
          {...(sort && { sortDescriptor: { column: sort.key, direction: sort.direction } })}
          {...(onSortChange && {
            onSortChange: (next) =>
              onSortChange({ key: String(next.column), direction: next.direction }),
          })}
          className="w-full border-collapse text-left"
        >
          <TableHeader className="border-b border-line">
            {selection && (
              <Column className="w-target px-2">
                <Tick label={selection.allLabel} />
              </Column>
            )}
            {columns.map((column, index) => (
              <Column
                key={column.key}
                id={column.key}
                isRowHeader={index === 0}
                allowsSorting={column.isSortable ?? false}
                className={`${cell} min-h-target cursor-default type-caption text-ink-2 ${column.align === 'end' ? 'text-right' : ''}`}
              >
                {({ sortDirection }) => (
                  <span className="inline-flex items-center gap-1">
                    {column.label}
                    {sortDirection && (
                      <Icon icon={sortDirection === 'ascending' ? ArrowUp : ArrowDown} size="sm" />
                    )}
                  </span>
                )}
              </Column>
            ))}
          </TableHeader>
          <TableBody
            renderEmptyState={() => <p className="p-5 type-label text-ink-2">{emptyLabel}</p>}
          >
            {rows.map((row) => (
              <Row key={row.id} id={row.id} className="border-b border-line selected:bg-s2">
                {selection && (
                  <Cell className="px-2">
                    <Tick label={selection.rowLabel} />
                  </Cell>
                )}
                {columns.map((column) => (
                  <Cell
                    key={column.key}
                    className={`${cell} type-label ${column.align === 'end' ? 'text-right tabular-nums' : ''}`}
                  >
                    {row.cells[column.key]}
                  </Cell>
                ))}
              </Row>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}

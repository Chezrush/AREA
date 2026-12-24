import { ArrowDown, ArrowUp, ArrowUpDown, Check, Minus } from 'lucide-react';
import { type ReactNode, useSyncExternalStore } from 'react';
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
  /** Left out under 640 px: the row keeps only what identifies it. */
  isHiddenOnSmall?: boolean;
  /** Left out under 1240 px too, such as on a tablet: for what only helps to compare. */
  isHiddenOnMedium?: boolean;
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
  /** Announced while the first rows are loading, such as "Loading…". */
  loadingLabel?: string;
  sort?: Sort;
  /** The parent sorts the rows. */
  onSortChange?: (sort: Sort) => void;
  selection?: Selection;
  /** Under the rows, such as a Pagination. */
  footer?: ReactNode;
}

const head = 'px-3 py-2 align-middle whitespace-nowrap border-b border-line';
/** Whether the window is at most that wide. */
function useIsNarrow(maxWidth: number) {
  const query = `(max-width: ${maxWidth}px)`;
  return useSyncExternalStore(
    (onChange) => {
      const media = window.matchMedia?.(query);
      media?.addEventListener('change', onChange);
      return () => media?.removeEventListener('change', onChange);
    },
    () => window.matchMedia?.(query).matches ?? false,
    () => false,
  );
}

// A hovered or selected row is one rounded stripe.
const cell =
  'px-3 py-[11px] align-middle border-t border-line group-first/row:border-t-0 group-hover/row:bg-s2 group-selected/row:bg-s2 group-hover/row:first:rounded-l-[14px] group-hover/row:last:rounded-r-[14px] group-selected/row:first:rounded-l-[14px] group-selected/row:last:rounded-r-[14px]';

function Tick({ label }: { label: string }) {
  return (
    <Checkbox
      slot="selection"
      aria-label={label}
      className="group flex size-target cursor-pointer items-center justify-center"
    >
      {({ isSelected, isIndeterminate }) => (
        <span className="flex size-5 items-center justify-center rounded-chip border-2 border-edge group-selected:border-accent group-selected:bg-accent group-selected:text-on-accent group-indeterminate:border-accent group-indeterminate:bg-accent group-indeterminate:text-on-accent group-focus-visible:outline-3 group-focus-visible:outline-ink">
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

// Bars of uneven lengths, so that the shape reads as text.
const barWidths = ['w-[70%]', 'w-[55%]', 'w-[40%]', 'w-[62%]', 'w-[48%]'];

/** The shape of the table before its first rows: its columns, and lines of bars. */
function Loading({
  columns,
  label,
}: {
  columns: readonly DataColumn[];
  label: string | undefined;
}) {
  return (
    <>
      {label !== undefined && (
        <p role="status" className="sr-only">
          {label}
        </p>
      )}
      {Array.from({ length: 11 }, (_, line) => (
        <div
          // The lines are never reordered.
          // biome-ignore lint/suspicious/noArrayIndexKey: position is their identity.
          key={line}
          className={`flex gap-[18px] px-3 ${line === 0 ? 'py-[14px]' : 'py-4'} ${line > 1 ? 'border-t border-line' : ''}`}
        >
          {columns.map((column, index) => (
            <span key={column.key} className={`min-w-0 ${index === 0 ? 'flex-[2.2]' : 'flex-1'}`}>
              <span
                className={`block overflow-hidden rounded-chip ${line === 0 ? 'h-[10px] w-[40%]' : `h-[14px] ${barWidths[(line + index) % barWidths.length]}`}`}
              >
                <Skeleton />
              </span>
            </span>
          ))}
        </div>
      ))}
    </>
  );
}

/** Records compared column by column. */
export function DataTable({
  label,
  columns: allColumns,
  rows,
  emptyLabel,
  isLoading = false,
  loadingLabel,
  sort,
  onSortChange,
  selection,
  footer,
}: DataTableProps) {
  // Left out of the table, not hidden by CSS: the arrow keys would still stop on a hidden cell.
  const isSmall = useIsNarrow(639);
  const isMedium = useIsNarrow(1239);
  const columns = allColumns.filter(
    (column) => !(column.isHiddenOnSmall && isSmall) && !(column.isHiddenOnMedium && isMedium),
  );
  return (
    <div
      aria-busy={isLoading}
      className="w-full rounded-[28px] bg-s1 px-3 pt-[6px] pb-[10px] text-ink"
    >
      <div className="overflow-x-auto">
        {/* The table stays while rows are refreshed, so keyboard focus is not lost. */}
        {isLoading && rows.length === 0 ? (
          <Loading columns={columns} label={loadingLabel} />
        ) : (
          <Table
            aria-label={label}
            selectionMode={selection ? 'multiple' : 'none'}
            {...(selection && {
              selectedKeys: [...selection.selected],
              onSelectionChange: (keys) => {
                const here = new Set(rows.map((row) => row.id));
                const elsewhere = selection.selected.filter((id) => !here.has(id));
                // "All" and "none" speak of the rows shown: the other pages keep their ticks.
                if (keys === 'all') selection.onChange([...elsewhere, ...here]);
                else selection.onChange(keys.size === 0 ? elsewhere : [...keys].map(String));
              },
            })}
            {...(sort && { sortDescriptor: { column: sort.key, direction: sort.direction } })}
            {...(onSortChange && {
              onSortChange: (next) =>
                onSortChange({ key: String(next.column), direction: next.direction }),
            })}
            className="w-full border-separate border-spacing-0 text-left"
          >
            <TableHeader>
              {selection && (
                <Column className="w-target border-b border-line px-2">
                  <Tick label={selection.allLabel} />
                </Column>
              )}
              {columns.map((column, index) => (
                <Column
                  key={column.key}
                  id={column.key}
                  isRowHeader={index === 0}
                  allowsSorting={column.isSortable ?? false}
                  className={`${head} min-h-target cursor-default type-caption font-bold text-ink-2 aria-[sort=ascending]:text-ink aria-[sort=descending]:text-ink ${column.align === 'end' ? 'text-right' : ''}`}
                >
                  {({ sortDirection }) => (
                    <span className="inline-flex min-h-[36px] items-center gap-1">
                      {column.label}
                      {column.isSortable && (
                        <Icon
                          icon={
                            sortDirection === 'ascending'
                              ? ArrowUp
                              : sortDirection === 'descending'
                                ? ArrowDown
                                : ArrowUpDown
                          }
                          size="sm"
                        />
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
                <Row key={row.id} id={row.id} className="group/row motion-safe:animate-monte">
                  {selection && (
                    <Cell className={`${cell} px-2`}>
                      <Tick label={selection.rowLabel} />
                    </Cell>
                  )}
                  {columns.map((column) => (
                    <Cell
                      key={column.key}
                      className={`${cell} text-[length:0.9375rem] ${column.align === 'end' ? 'text-right whitespace-nowrap tabular-nums' : ''}`}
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
      {footer}
    </div>
  );
}

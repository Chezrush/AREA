import { ArrowDown, ArrowUp, ArrowUpDown, Check, GripVertical, Minus } from 'lucide-react';
import { type ReactNode, type RefObject, useEffect, useRef, useSyncExternalStore } from 'react';
import {
  Button,
  Cell,
  Checkbox,
  Column,
  Row,
  type SortDescriptor,
  Table,
  TableBody,
  TableHeader,
  useDragAndDrop,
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
  /** The name of the row in words, for type-ahead and dragging, when its first cell is not text. */
  textValue?: string;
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

/** Rows the reader puts in order, by dragging them or with the keyboard. */
export interface Reorder {
  /** Receives every row id in its new order. */
  onReorder: (ids: string[]) => void;
  /** Name of the handle of a row; the name of the row is read after it. */
  handleLabel: string;
  /** Name of the column of the handles. */
  columnLabel: string;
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
  reorder?: Reorder;
  /** Opens a record, on a press or Enter. The keys J and K then move from row to row. */
  onRowAction?: (id: string) => void;
  /** The row whose detail is shown beside the table. `label` is read after its name. */
  current?: { id: string; label: string };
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

/** J and K move the focus down and up the rows while it is in the table. */
function useRowKeys(table: RefObject<HTMLElement | null>, isEnabled: boolean) {
  useEffect(() => {
    if (!isEnabled) return;
    const onKeyDown = (event: KeyboardEvent) => {
      const step = { j: 1, k: -1 }[event.key];
      if (step === undefined || event.metaKey || event.ctrlKey || event.altKey) return;
      // A single letter shortcut must only work where the focus is (WCAG 2.1.4).
      const target = event.target instanceof Element ? event.target : null;
      if (!target || !table.current?.contains(target)) return;
      if (target.closest('input, textarea, select, [contenteditable]')) return;
      const rows = [...(table.current?.querySelectorAll<HTMLElement>('tbody [role="row"]') ?? [])];
      const current = rows.findIndex((row) => row.contains(document.activeElement));
      const next = rows[current < 0 ? 0 : current + step];
      if (!next) return;
      // Before the type-ahead of the table takes the letter.
      event.preventDefault();
      event.stopPropagation();
      next.focus();
    };
    document.addEventListener('keydown', onKeyDown, true);
    return () => document.removeEventListener('keydown', onKeyDown, true);
  }, [table, isEnabled]);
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
  onRowAction,
  current,
  reorder,
  footer,
}: DataTableProps) {
  const { dragAndDropHooks } = useDragAndDrop({
    getItems: (keys) => [...keys].map((key) => ({ 'text/plain': String(key) })),
    onReorder: ({ keys, target }) => {
      // Dropped on itself: nothing moves.
      if (keys.has(target.key)) return;
      const moved = rows.filter((row) => keys.has(row.id)).map((row) => row.id);
      const ids = rows.map((row) => row.id).filter((id) => !moved.includes(id));
      const after = target.dropPosition === 'after' ? 1 : 0;
      ids.splice(ids.indexOf(String(target.key)) + after, 0, ...moved);
      reorder?.onReorder(ids);
    },
  });
  const body = useRef<HTMLDivElement>(null);
  useRowKeys(body, onRowAction !== undefined);
  // Left out of the table, not hidden by CSS: the arrow keys would still stop on a hidden cell.
  const isSmall = useIsNarrow(639);
  const isMedium = useIsNarrow(1239);
  const columns = allColumns.filter(
    (column) => !(column.isHiddenOnSmall && isSmall) && !(column.isHiddenOnMedium && isMedium),
  );
  const nameOf = (row: DataRow) => {
    const first = row.cells[allColumns[0]?.key ?? ''];
    return row.textValue ?? (typeof first === 'string' ? first : undefined);
  };
  return (
    <div
      ref={body}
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
            {...(reorder && { dragAndDropHooks })}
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
            {...(onRowAction && { onRowAction: (key) => onRowAction(String(key)) })}
            {...(sort && { sortDescriptor: { column: sort.key, direction: sort.direction } })}
            {...(onSortChange && {
              onSortChange: (next) =>
                onSortChange({ key: String(next.column), direction: next.direction }),
            })}
            className="w-full border-separate border-spacing-0 text-left"
          >
            <TableHeader>
              {reorder && (
                <Column className="w-target border-b border-line px-2">
                  <span className="sr-only">{reorder.columnLabel}</span>
                </Column>
              )}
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
                <Row
                  key={row.id}
                  id={row.id}
                  className={`group/row motion-safe:animate-monte ${onRowAction ? 'cursor-pointer' : ''}`}
                >
                  {reorder && (
                    <Cell className={`${cell} px-2`}>
                      <Button
                        slot="drag"
                        aria-label={[reorder.handleLabel, nameOf(row)].filter(Boolean).join(' ')}
                        className="flex size-target cursor-grab items-center justify-center rounded-full text-ink-2"
                      >
                        <Icon icon={GripVertical} size="sm" />
                      </Button>
                    </Cell>
                  )}
                  {selection && (
                    <Cell className={`${cell} px-2`}>
                      <Tick label={selection.rowLabel} />
                    </Cell>
                  )}
                  {columns.map((column, index) => (
                    <Cell
                      key={column.key}
                      {...(index === 0 && { textValue: nameOf(row) ?? '' })}
                      className={`${cell} text-[length:0.9375rem] ${column.align === 'end' ? 'text-right whitespace-nowrap tabular-nums' : ''} ${row.id === current?.id ? 'bg-s2 first:rounded-l-[14px] last:rounded-r-[14px]' : ''}`}
                    >
                      {row.cells[column.key]}
                      {index === 0 && row.id === current?.id && (
                        <span className="sr-only">, {current.label}</span>
                      )}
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

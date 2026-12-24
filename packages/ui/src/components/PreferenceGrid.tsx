import { Switch } from './Switch';

/** One column of a {@link PreferenceGrid}, such as a way of being told. */
export interface PreferenceColumn {
  id: string;
  label: string;
}

/** One line of a {@link PreferenceGrid}, such as an event. */
export interface PreferenceRow {
  id: string;
  title: string;
  description?: string;
}

/** Props of {@link PreferenceGrid}. */
export interface PreferenceGridProps {
  /** Names the table, such as "Notifications". */
  label: string;
  /** Heading of the first column, such as "When". */
  rowHeading: string;
  columns: readonly PreferenceColumn[];
  rows: readonly PreferenceRow[];
  isOn: (rowId: string, columnId: string) => boolean;
  onChange: (rowId: string, columnId: string, isOn: boolean) => void;
  /** Name of one switch, such as "An AREA fails, by e-mail". */
  switchLabel: (row: PreferenceRow, column: PreferenceColumn) => string;
  isDisabled?: boolean;
}

/** Switches in a table: what to be told about, and how. */
export function PreferenceGrid({
  label,
  rowHeading,
  columns,
  rows,
  isOn,
  onChange,
  switchLabel,
  isDisabled = false,
}: PreferenceGridProps) {
  return (
    <div className="min-w-0 overflow-x-auto">
      <table aria-label={label} className="w-full border-collapse text-ink">
        <thead>
          <tr className="type-caption text-ink-2">
            <th scope="col" className="px-1 pb-[10px] text-left font-normal">
              {rowHeading}
            </th>
            {columns.map((column) => (
              <th
                key={column.id}
                scope="col"
                className="w-[120px] px-[14px] pb-[10px] font-normal max-sm:w-[84px] max-sm:px-1"
              >
                {column.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id} className="border-t border-line">
              <th scope="row" className="px-1 py-[14px] text-left type-body-strong">
                {row.title}
                {row.description !== undefined && (
                  <span className="block type-label font-medium text-ink-2">{row.description}</span>
                )}
              </th>
              {columns.map((column) => (
                <td key={column.id} className="px-[14px] py-[14px] text-center max-sm:px-1">
                  <Switch
                    label={switchLabel(row, column)}
                    isSelected={isOn(row.id, column.id)}
                    onChange={(next) => onChange(row.id, column.id, next)}
                    isDisabled={isDisabled}
                  />
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

import { type ReactNode, useId } from 'react';

/** A list of {@link SettingRow}. */
export function SettingList({ children, label }: { children: ReactNode; label: string }) {
  return (
    <ul
      aria-label={label}
      className="flex flex-col rounded-[28px] bg-s1 px-[24px] py-2 text-ink max-sm:px-[18px]"
    >
      {children}
    </ul>
  );
}

/** Props of {@link SettingRow}. */
export interface SettingRowProps {
  title: string;
  /** A StatusBadge, such as "Changed". */
  badge?: ReactNode;
  description?: string;
  /** The default value and the accepted range. */
  note?: string;
  /**
   * Renders the control. It is given the ids of the title and of the description, to name and
   * describe a control that has no visible label of its own.
   */
  children: (ids: { labelledBy: string; describedBy: string }) => ReactNode;
}

/** One setting: what it does on the left, its control on the right. */
export function SettingRow({ title, badge, description, note, children }: SettingRowProps) {
  const id = useId();
  const labelledBy = `${id}-title`;
  const describedBy = `${id}-text`;
  return (
    <li className="grid grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)] items-center gap-x-[28px] gap-y-[10px] border-t border-line px-1 py-[18px] first:border-t-0 max-md:grid-cols-1">
      <div>
        <div className="flex flex-wrap items-center gap-2">
          <p id={labelledBy} className="type-body-strong">
            {title}
          </p>
          {badge}
        </div>
        <div id={describedBy}>
          {description !== undefined && <p className="mt-1 type-label text-ink-2">{description}</p>}
          {note !== undefined && <p className="mt-[6px] type-caption text-ink-2">{note}</p>}
        </div>
      </div>
      <div className="min-w-0">{children({ labelledBy, describedBy })}</div>
    </li>
  );
}

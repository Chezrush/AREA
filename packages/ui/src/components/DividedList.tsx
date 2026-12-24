import type { ReactNode } from 'react';

/** Props of {@link DividedList}. */
export interface DividedListProps {
  /** Names the list when no title around it does. */
  label?: string;
  /** DividedRows. */
  children: ReactNode;
}

/** Lines told apart by a hairline, inside a Panel or a card that already is a surface. */
export function DividedList({ label, children }: DividedListProps) {
  return (
    <ul {...(label !== undefined && { 'aria-label': label })} className="flex flex-col text-ink">
      {children}
    </ul>
  );
}

/** Props of {@link DividedRow}. */
export interface DividedRowProps {
  title: ReactNode;
  subtitle?: ReactNode;
  /** The title is running text, such as a note, and the subtitle says who wrote it. */
  isProse?: boolean;
  /** Before the text, such as a ServiceDrop or an Icon. */
  leading?: ReactNode;
  /** After the text, such as a StatusBadge, a number or ToolButtons. */
  trailing?: ReactNode;
  /** Under the text, such as a Meter or Chips. */
  children?: ReactNode;
  /**
   * For several controls in `trailing`: they sit after the text, and go under it when the row is
   * too narrow for both.
   */
  isWrapping?: boolean;
}

/** One line of a {@link DividedList}. */
export function DividedRow({
  title,
  subtitle,
  isProse = false,
  leading,
  trailing,
  children,
  isWrapping = false,
}: DividedRowProps) {
  // With something under the text, what is on the sides stays by the title.
  const align = children === undefined ? 'items-center' : 'items-start';
  return (
    <li
      className={`flex min-h-[52px] gap-3 border-t border-line py-2 first:border-t-0 ${align} ${isWrapping ? 'flex-wrap' : ''}`}
    >
      {leading}
      <div
        className={`min-w-0 flex-1 [overflow-wrap:anywhere] ${isWrapping ? 'basis-[240px]' : ''}`}
      >
        <p className={isProse ? 'font-medium' : 'type-body-strong'}>{title}</p>
        {subtitle !== undefined && <p className="mt-[3px] type-label text-ink-2">{subtitle}</p>}
        {children !== undefined && <div className="mt-2 flex flex-col gap-2">{children}</div>}
      </div>
      {trailing !== undefined && (
        <div
          className={`flex items-center gap-3 type-body-strong tabular-nums ${isWrapping ? 'flex-wrap' : 'shrink-0'}`}
        >
          {trailing}
        </div>
      )}
    </li>
  );
}

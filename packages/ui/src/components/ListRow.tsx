import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';

/** A list of {@link ListRow}. */
export function List({ children, label }: { children: ReactNode; label?: string }) {
  return (
    <ul
      {...(label !== undefined && { 'aria-label': label })}
      className="flex flex-col divide-y divide-line rounded-card bg-surface"
    >
      {children}
    </ul>
  );
}

/** Props of {@link ListRow}. */
export interface ListRowProps {
  title: string;
  subtitle?: string;
  /** Before the text, such as an Avatar or a ServiceDrop. */
  leading?: ReactNode;
  /** After the text, such as a Switch. It stays outside the link. */
  trailing?: ReactNode;
  /** Where the title and subtitle lead. */
  href?: string;
}

/** One line of a List. */
export function ListRow({ title, subtitle, leading, trailing, href }: ListRowProps) {
  const text = (
    <>
      <span className="type-body-strong">{title}</span>
      {subtitle !== undefined && <span className="type-caption text-ink-2">{subtitle}</span>}
    </>
  );
  const column = 'flex min-h-target min-w-0 flex-1 flex-col justify-center';
  return (
    <li className="flex items-center gap-4 px-4 py-3 text-ink">
      {leading}
      {href === undefined ? (
        <div className={column}>{text}</div>
      ) : (
        <Link href={href} className={`${column} cursor-pointer no-underline hover:underline`}>
          {text}
        </Link>
      )}
      {trailing}
    </li>
  );
}

import { ChevronRight } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Link } from 'react-aria-components';
import { Icon } from './Icon';

/** Props of {@link RunList}. */
export interface RunListProps {
  /** Such as the day of the runs. Without it the list is named by `label`. */
  title?: string;
  /** Names a list without a title. */
  label?: string;
  /** A line between the rows, such as for decisions already taken. */
  isDivided?: boolean;
  /** RunRows. */
  children: ReactNode;
}

/** Runs or AREAs as lines of a shared surface, such as the runs of one day. */
export function RunList({ title, label, isDivided = false, children }: RunListProps) {
  const id = useId();
  return (
    <section
      {...(title === undefined ? { 'aria-label': label } : { 'aria-labelledby': id })}
      className="@container flex min-w-0 flex-col gap-[10px] text-ink"
    >
      {title !== undefined && (
        <h2 id={id} className="pl-1 type-title-3">
          {title}
        </h2>
      )}
      <ul
        className={`flex flex-col rounded-[34px] bg-surface p-[6px] ${isDivided ? 'divide-y divide-line *:rounded-none' : ''}`}
      >
        {children}
      </ul>
    </section>
  );
}

/** Props of {@link RunRow}. */
export interface RunRowProps {
  title: string;
  subtitle: string;
  /** Such as the hour of a run, written as a poster. */
  time?: string;
  /** A FlowChain of size "sm". Hidden when the list is narrow: say the services elsewhere. */
  chain?: ReactNode;
  /** A StatusBadge. */
  status?: ReactNode;
  /** Under the status, such as the duration. */
  detail?: string;
  href?: string;
}

/** One line of a {@link RunList}. */
export function RunRow({ title, subtitle, time, chain, status, detail, href }: RunRowProps) {
  const name = <span className="block type-body-strong [overflow-wrap:anywhere]">{title}</span>;
  return (
    <li
      className={`relative flex min-h-[76px] flex-wrap items-center gap-x-[22px] gap-y-2 rounded-[26px] px-[22px] py-4 motion-safe:animate-monte @min-[720px]:flex-nowrap ${href === undefined ? '' : 'hover:bg-s2'}`}
    >
      {time !== undefined && (
        <span className="w-[76px] shrink-0 font-poster text-[2rem] leading-none font-black tabular-nums [font-stretch:64%]">
          {time}
        </span>
      )}
      <span className="min-w-[160px] flex-[1.4_1_0]">
        {href === undefined ? (
          name
        ) : (
          // The link covers the whole row.
          <Link
            href={href}
            className="cursor-pointer rounded-chip no-underline after:absolute after:inset-0 after:rounded-[26px]"
          >
            {name}
          </Link>
        )}
        <span className="block type-label text-ink-2 [overflow-wrap:anywhere]">{subtitle}</span>
      </span>
      {chain !== undefined && (
        <span className="hidden w-[300px] shrink-0 @min-[720px]:flex">{chain}</span>
      )}
      {(status !== undefined || detail !== undefined) && (
        <span
          // Without a chain the outcome ends the row.
          className={`flex flex-col gap-1 ${chain === undefined ? 'ml-auto items-end' : 'items-start @min-[720px]:flex-[1_1_0]'}`}
        >
          {status}
          {detail !== undefined && <span className="type-caption text-ink-2">{detail}</span>}
        </span>
      )}
      {href !== undefined && (
        <span
          className={`flex text-ink-2 ${chain === undefined && (status ?? detail) !== undefined ? '' : 'ml-auto'}`}
        >
          <Icon icon={ChevronRight} />
        </span>
      )}
    </li>
  );
}

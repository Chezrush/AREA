import { ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';

/** Props of {@link StatTile}. */
export type StatTileProps = {
  /** A StatusBadge that names what is counted. */
  badge: ReactNode;
  value: string;
} & (
  | {
      /** Where the details are, such as "See in Runs". */
      linkLabel: string;
      href: string;
    }
  /** A number that leads nowhere. */
  | { linkLabel?: never; href?: never }
);

const tile =
  'flex min-w-0 flex-col items-start gap-[6px] rounded-[26px] bg-s1 px-[20px] py-[18px] text-ink';

/** One big number, and a way to what it counts when there is one. */
export function StatTile({ badge, value, linkLabel, href }: StatTileProps) {
  const figure = (
    <>
      {badge}
      <span className="poster-section tabular-nums [font-size:3.4rem]">{value}</span>
    </>
  );
  if (href === undefined) return <div className={tile}>{figure}</div>;
  return (
    <Link
      href={href}
      className={`${tile} cursor-pointer no-underline hover:bg-s2 motion-safe:hover:-translate-y-[3px] ${press}`}
    >
      {figure}
      <span className="inline-flex items-center gap-[6px] type-label text-ink-2">
        {linkLabel}
        <Icon icon={ChevronRight} size="sm" />
      </span>
    </Link>
  );
}

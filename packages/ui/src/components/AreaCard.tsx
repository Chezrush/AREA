import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';

/** Props of {@link AreaCard}. */
export interface AreaCardProps {
  name: string;
  /** Where the name leads. The whole card is not a link: it holds controls. */
  href: string;
  /** A FlowChain. */
  chain: ReactNode;
  /** A StatusBadge. */
  status?: ReactNode;
  /** Such as the last run. */
  meta?: string;
  /** A Switch or a Menu. */
  actions?: ReactNode;
  isPaused?: boolean;
}

/** One AREA in a list. */
export function AreaCard({
  name,
  href,
  chain,
  status,
  meta,
  actions,
  isPaused = false,
}: AreaCardProps) {
  return (
    <article className="flex flex-wrap items-center gap-5 rounded-card bg-surface p-5 text-ink">
      <div className="flex min-w-0 flex-1 flex-col items-start gap-3">
        <h3 className="type-title-3">
          <Link
            href={href}
            className={`cursor-pointer no-underline hover:underline ${isPaused ? 'text-ink-2' : 'text-ink'}`}
          >
            {name}
          </Link>
        </h3>
        {chain}
      </div>
      <div className="flex flex-col items-end gap-2">
        {status}
        {meta !== undefined && <p className="type-caption text-ink-2">{meta}</p>}
      </div>
      {actions}
    </article>
  );
}

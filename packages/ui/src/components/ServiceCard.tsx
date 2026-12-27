import type { ReactNode } from 'react';

/** Props of {@link ServiceCard}. */
export interface ServiceCardProps {
  name: string;
  /** Level of the name in the page, 3 by default. */
  level?: 2 | 3;
  /** A ServiceDrop of size "lg". */
  mark: ReactNode;
  /** The account that is linked. */
  account?: string;
  /** After the account, such as since when. */
  detail?: string;
  /** Between the account and the detail. "·" by default. */
  separator?: string;
  /** A StatusBadge. */
  status?: ReactNode;
  /** PointLists and links of what depends on it. */
  children?: ReactNode;
  /** Buttons, kept at the bottom of the card. */
  actions?: ReactNode;
}

/** One service of the person: what it is linked to and what it allows. */
export function ServiceCard({
  name,
  level = 3,
  mark,
  account,
  detail,
  separator = '·',
  status,
  children,
  actions,
}: ServiceCardProps) {
  const Title = `h${level}` as const;
  return (
    <article
      aria-label={name}
      className="flex min-w-0 flex-col gap-[18px] rounded-[34px] bg-surface p-5 text-ink"
    >
      <div className="flex flex-wrap items-center gap-4">
        {mark}
        <div className="min-w-0 flex-[1_1_130px]">
          <Title className="poster-card [overflow-wrap:anywhere]">{name}</Title>
          {(account !== undefined || detail !== undefined) && (
            <p className="type-label [overflow-wrap:anywhere]">
              {account}
              {detail !== undefined && (
                <span className="text-ink-2">
                  {account === undefined ? detail : ` ${separator} ${detail}`}
                </span>
              )}
            </p>
          )}
        </div>
        {status}
      </div>
      {children}
      {actions !== undefined && (
        <div className="mt-auto flex flex-wrap items-center gap-[10px]">{actions}</div>
      )}
    </article>
  );
}

import { Hourglass } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { Meter } from 'react-aria-components';
import { Icon } from './Icon';

/** How long a review still waits. */
export interface Expiry {
  /** Such as "Expires in". */
  label: string;
  /** Such as "2 h 48 min". */
  remaining: string;
  /** Share of the delay still left, from 0 to 100. */
  percent: number;
  /** What happens at the end, such as "Without an answer the step is refused". */
  hint: string;
}

/** Props of {@link ReviewCard}. */
export interface ReviewCardProps {
  title: string;
  /** A ServiceDrop of size "lg". */
  mark: ReactNode;
  subtitle: string;
  expiry: Expiry;
  /** Above the content, such as "What will be sent if you approve". */
  contentLabel: string;
  /** What will be sent: a KeyValue, or the fields while it is edited. */
  children: ReactNode;
  /** Approve, edit and refuse. */
  actions: ReactNode;
  isEditing?: boolean;
  /** Level of the title, 3 by default. */
  level?: 2 | 3;
}

/** A step that waits for an approval, with exactly what it will send. */
export function ReviewCard({
  title,
  mark,
  subtitle,
  expiry,
  contentLabel,
  children,
  actions,
  isEditing = false,
  level = 3,
}: ReviewCardProps) {
  const id = useId();
  const Tag = `h${level}` as const;
  return (
    <article
      aria-labelledby={id}
      className={`flex min-w-0 flex-col gap-[18px] rounded-block bg-surface px-[28px] py-[26px] text-ink motion-safe:animate-monte max-sm:px-[18px] max-sm:py-[20px] ${isEditing ? 'shadow-[inset_0_0_0_3px_var(--area-ink)]' : ''}`}
    >
      <div className="flex flex-wrap items-center gap-x-[18px] gap-y-[14px]">
        {mark}
        <div className="min-w-0 flex-[1_1_280px]">
          <Tag id={id} className="poster-section [overflow-wrap:anywhere]">
            {title}
          </Tag>
          <p className="type-label text-ink-2">{subtitle}</p>
        </div>
        <div className="flex min-w-[200px] flex-[0_1_260px] flex-col gap-2">
          <p className="flex items-center gap-[6px] type-label">
            <Icon icon={Hourglass} size="sm" />
            <span>
              {expiry.label} <strong className="tabular-nums">{expiry.remaining}</strong>
            </span>
          </p>
          <Meter
            aria-label={expiry.label}
            value={expiry.percent}
            valueLabel={expiry.remaining}
            className="block h-[10px] overflow-hidden rounded-chip bg-s2"
          >
            {({ percentage }) => (
              <span
                className="block h-full origin-left rounded-chip bg-mandarine motion-safe:animate-barre"
                style={{ transform: `scaleX(${percentage / 100})` }}
              />
            )}
          </Meter>
          <p className="type-caption text-ink-2">{expiry.hint}</p>
        </div>
      </div>
      <div className="min-w-0">
        <p className="mb-2 type-caption text-ink-2">{contentLabel}</p>
        {isEditing ? (
          <div className="flex flex-col gap-4">{children}</div>
        ) : (
          <div className="rounded-card bg-s2 px-[18px] py-4">{children}</div>
        )}
      </div>
      <div className="flex flex-wrap gap-[10px]">{actions}</div>
    </article>
  );
}

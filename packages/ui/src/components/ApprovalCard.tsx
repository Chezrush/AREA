import { type LucideIcon, Stamp } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { type Fact, FactList } from './FactList';
import { ServiceDrop } from './ServiceDrop';

/** Props of {@link ApprovalCard}. */
export interface ApprovalCardProps {
  /** The action waiting for a second person. */
  title: string;
  icon?: LucideIcon;
  /** A StatusBadge: pending, approved, rejected or expired. */
  status: ReactNode;
  /** What the action will do. */
  facts?: readonly Fact[];
  /** Where the request stands, in one strong sentence, such as after it was approved. */
  summary?: string;
  /** Who asked, when and why. */
  meta: ReactNode;
  /** Buttons or a link. */
  actions?: ReactNode;
}

/** A serious action that a second person has to accept. */
export function ApprovalCard({
  title,
  icon = Stamp,
  status,
  facts,
  summary,
  meta,
  actions,
}: ApprovalCardProps) {
  const id = useId();
  return (
    <article
      aria-labelledby={id}
      className="flex flex-col gap-3 rounded-[28px] border-2 border-orgeat bg-s1 px-[20px] py-[18px] text-ink"
    >
      <div className="flex flex-wrap items-center gap-x-[14px] gap-y-[10px]">
        <ServiceDrop mark="" icon={icon} color="orgeat" />
        <h3 id={id} className="flex-[1_1_12ch] type-body-strong [font-size:1.125rem]">
          {title}
        </h3>
        {status}
      </div>
      {facts !== undefined && <FactList facts={facts} />}
      {summary !== undefined && <p className="font-semibold">{summary}</p>}
      <p className="type-label text-ink-2">{meta}</p>
      {actions !== undefined && (
        <div className="flex flex-wrap items-start gap-[10px]">{actions}</div>
      )}
    </article>
  );
}

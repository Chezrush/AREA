import type { LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Heading, type HeadingProps } from './Heading';
import { ServiceDrop } from './ServiceDrop';
import { Text } from './Text';

/** Props of {@link EmptyState}. */
export interface EmptyStateProps {
  title: string;
  /** What to do next. */
  body: string;
  action?: ReactNode;
  /** Decorative drawing above the title, three drops by default. `null` removes it. */
  illustration?: ReactNode;
  /** Level of the title in the page, 2 by default. */
  level?: HeadingProps['level'];
  /** "compact" is the card of a list or a panel: one drop, a smaller title. */
  size?: 'full' | 'compact';
  /** The icon of the drop of a compact card. */
  icon?: LucideIcon;
  /** The reason in one strong sentence, above the body of a compact card, such as for a role. */
  lead?: string;
}

const drops = (
  <div className="mb-[10px] flex items-center">
    <ServiceDrop mark="" size="lg" />
    <span className="-ml-[6px] flex">
      <ServiceDrop mark="" color="orgeat" />
    </span>
    <span className="-ml-1 flex">
      <ServiceDrop mark="" size="sm" />
    </span>
  </div>
);

const compactTitle =
  'poster-section text-balance [font-size:3rem] [overflow-wrap:anywhere] max-sm:[font-size:clamp(1.75rem,8.6vw,2.5rem)]';

/** What a list shows when it has nothing, or a section the reader may not open. */
export function EmptyState({
  title,
  body,
  action,
  illustration,
  level = 2,
  size = 'full',
  icon,
  lead,
}: EmptyStateProps) {
  if (size === 'compact') {
    const Title = `h${level}` as const;
    return (
      <div
        className={`flex flex-col items-start bg-s1 text-ink max-sm:px-[18px] max-sm:py-[20px] ${
          lead === undefined
            ? 'gap-[14px] rounded-[34px] px-[40px] py-[48px]'
            : 'max-w-[760px] gap-4 rounded-[28px] p-[40px]'
        }`}
      >
        {illustration !== undefined ? (
          illustration !== null && <div aria-hidden="true">{illustration}</div>
        ) : (
          <span className="flex [&_svg]:size-[26px]">
            <ServiceDrop mark="" size="lg" {...(icon && { icon })} />
          </span>
        )}
        <Title className={compactTitle}>{title}</Title>
        {lead !== undefined && <p className="type-body-strong">{lead}</p>}
        <p className="max-w-[56ch] font-medium text-ink-2">{body}</p>
        {action !== undefined && <div className="flex flex-wrap gap-[10px]">{action}</div>}
      </div>
    );
  }

  return (
    <div className="flex flex-col items-start gap-[18px] rounded-[44px] bg-surface px-[clamp(24px,5vw,64px)] py-[56px] text-ink max-sm:py-7">
      {illustration !== null && <div aria-hidden="true">{illustration ?? drops}</div>}
      <Heading level={level} size="banner">
        {title}
      </Heading>
      <div className="max-w-[62ch]">
        <Text tone="muted">{body}</Text>
      </div>
      {action !== undefined && <div className="flex flex-wrap gap-[10px]">{action}</div>}
    </div>
  );
}

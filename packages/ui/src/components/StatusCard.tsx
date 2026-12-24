import { ChevronRight, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';
import { ServiceDrop } from './ServiceDrop';
import type { Tone } from './tones';

/** Props of {@link StatusCard}. */
export interface StatusCardProps {
  icon: LucideIcon;
  tone?: Tone;
  title: string;
  /** A StatusBadge. */
  badge?: ReactNode;
  detail: string;
  href: string;
}

/** The state of one part of the product, or a queue of work, with a way to it. */
export function StatusCard({ icon, tone = 'orgeat', title, badge, detail, href }: StatusCardProps) {
  return (
    <Link
      href={href}
      className={`flex min-w-0 cursor-pointer gap-[14px] rounded-[26px] bg-s1 py-[18px] pr-[18px] pl-4 text-ink no-underline hover:bg-s2 motion-safe:hover:-translate-y-[3px] ${press} ${badge === undefined ? 'items-center' : 'items-start'}`}
    >
      <ServiceDrop mark="" icon={icon} color={tone} />
      <span className="flex min-w-0 flex-1 flex-col items-start gap-[6px]">
        <span className="type-body-strong">{title}</span>
        {badge}
        <span className="type-label text-ink-2">{detail}</span>
      </span>
      <span className="self-center text-ink-2">
        <Icon icon={ChevronRight} size="sm" />
      </span>
    </Link>
  );
}

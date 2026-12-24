import { Eye, LogOut, Timer } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from 'react-aria-components';
import { Icon } from './Icon';
import { press } from './press';
import { ServiceDrop } from './ServiceDrop';

/** Props of {@link ImpersonationBar}. */
export interface ImpersonationBarProps {
  /** Whose account is open, such as "AREA team · account of Lea Martin". */
  title: string;
  /** What may be done and why, such as "Read only · SUP-2318 · Nadia Benali". */
  detail: string;
  /** Time before the access ends, such as "24:12". */
  timeLeft: string;
  /** Says what the time is. */
  timeLabel: string;
  endLabel: string;
  onEnd: () => void;
  /** The account being looked at. */
  children: ReactNode;
}

/**
 * Keeps in sight that a team member is inside someone else's account: a bar that stays at the top,
 * and a frame around the whole window.
 */
export function ImpersonationBar({
  title,
  detail,
  timeLeft,
  timeLabel,
  endLabel,
  onEnd,
  children,
}: ImpersonationBarProps) {
  return (
    <div className="flex min-h-dvh flex-col">
      <section
        aria-label={title}
        className="sticky top-0 z-[55] flex flex-wrap items-center gap-x-4 gap-y-3 bg-curacao py-[10px] pr-[14px] pl-4 text-cassis motion-safe:animate-monte"
      >
        <ServiceDrop mark="" icon={Eye} color="orgeat" size="sm" />
        <p className="flex min-w-0 flex-[1_1_260px] flex-col leading-tight">
          <strong className="font-bold">{title}</strong>
          <span className="type-label">{detail}</span>
        </p>
        <p className="inline-flex min-h-[40px] items-center gap-[6px] rounded-full bg-cassis/10 px-3 font-bold tabular-nums">
          <Icon icon={Timer} size="sm" />
          <span className="sr-only">{timeLabel}</span>
          {timeLeft}
        </p>
        <Button
          onPress={onEnd}
          className={`inline-flex min-h-target cursor-pointer items-center gap-2 rounded-full bg-cassis px-4 font-bold text-orgeat focus-visible:outline-cassis ${press}`}
        >
          <Icon icon={LogOut} size="sm" />
          {endLabel}
        </Button>
      </section>
      {children}
      <span
        aria-hidden="true"
        className="pointer-events-none fixed inset-0 z-[60] border-4 border-curacao"
      />
    </div>
  );
}

import {
  Ban,
  CircleCheck,
  CircleX,
  Clock,
  LoaderCircle,
  type LucideIcon,
  Pause,
  RotateCw,
  TimerOff,
} from 'lucide-react';
import type { StatusKind } from './StatusBadge';

/** How each state of a run, as the API names it, looks. The word comes from the client. */
export const runStatus = {
  queued: { kind: 'neutral', icon: Clock },
  running: { kind: 'live', icon: LoaderCircle },
  retrying: { kind: 'warn', icon: RotateCw },
  suspended: { kind: 'ink', icon: Pause },
  succeeded: { kind: 'ok', icon: CircleCheck },
  failed: { kind: 'bad', icon: CircleX },
  rejected: { kind: 'bad', icon: Ban },
  expired: { kind: 'neutral', icon: TimerOff },
} as const satisfies Record<string, { kind: StatusKind; icon: LucideIcon }>;

/** A state of a run. */
export type RunState = keyof typeof runStatus;

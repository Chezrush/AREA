import {
  Ban,
  CircleAlert,
  CircleCheck,
  Hourglass,
  ListOrdered,
  LoaderCircle,
  type LucideIcon,
  RotateCw,
  TimerOff,
} from 'lucide-react-native';
import type { StatusKind } from './StatusBadge';

/** How each state of a run, as the API names it, looks. The word comes from the client. */
export const runStatus = {
  queued: { kind: 'neutral', icon: ListOrdered },
  running: { kind: 'live', icon: LoaderCircle },
  retrying: { kind: 'neutral', icon: RotateCw },
  suspended: { kind: 'warn', icon: Hourglass },
  succeeded: { kind: 'ok', icon: CircleCheck },
  failed: { kind: 'bad', icon: CircleAlert },
  rejected: { kind: 'neutral', icon: Ban },
  expired: { kind: 'neutral', icon: TimerOff },
} as const satisfies Record<string, { kind: StatusKind; icon: LucideIcon }>;

/** A state of a run. */
export type RunState = keyof typeof runStatus;

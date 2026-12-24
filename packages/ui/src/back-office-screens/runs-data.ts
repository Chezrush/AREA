import { CircleAlert, CircleCheck, Clock, LoaderCircle, RotateCw } from 'lucide-react';
import type { StatusKind } from '../components/StatusBadge';

export type RunState = 'running' | 'succeeded' | 'failed' | 'retry' | 'queued';

export const runStates = {
  running: { label: 'Running', kind: 'live', icon: LoaderCircle },
  succeeded: { label: 'Succeeded', kind: 'ok', icon: CircleCheck },
  failed: { label: 'Failed for good', kind: 'bad', icon: CircleAlert },
  retry: { label: 'Retry planned', kind: 'warn', icon: RotateCw },
  queued: { label: 'Queued', kind: 'neutral', icon: Clock },
} as const satisfies Record<RunState, { label: string; kind: StatusKind; icon: unknown }>;

export interface Run {
  id: string;
  time: string;
  /** 0 today, then days ago. */
  day: number;
  area: string;
  owner: string;
  service: string;
  mark: string;
  state: RunState;
  /** Where it stands, such as "Step 4 of 6". */
  where: string;
  seconds: number | undefined;
  /** Why it failed for good, such as "Token expired". */
  cause?: string;
}

type Row = readonly [
  string,
  string,
  number,
  string,
  string,
  string,
  RunState,
  string,
  number?,
  string?,
];

const rows: readonly Row[] = [
  [
    'ex_9Qa1bT4',
    '09:41:12',
    0,
    'Release published',
    'Léa Martin',
    'Discord',
    'running',
    'Step 4 of 6',
  ],
  ['ex_5Kd8mP2', '09:40:58', 0, 'Issue triage', 'Léa Martin', 'GitHub', 'succeeded', '4 of 4', 2.1],
  [
    'ex_7Hq2kV9',
    '09:40:30',
    0,
    'One mail, one task',
    'Malik Diallo',
    'Gmail',
    'failed',
    'Gmail · send limit',
    360,
    'Daily send limit',
  ],
  [
    'ex_2Nv6cR7',
    '09:39:47',
    0,
    'Standup reminder',
    'Hugo Bernard',
    'Discord',
    'succeeded',
    '2 of 2',
    0.8,
  ],
  [
    'ex_8Ws3fL5',
    '09:39:02',
    0,
    'Share your song',
    'Emma Girard',
    'Discord',
    'retry',
    'Discord · next try 09:42',
  ],
  [
    'ex_4Ty9hD6',
    '09:38:55',
    0,
    'Twitch live',
    'Léa Martin',
    'Twitch',
    'failed',
    'Twitch · token expired',
    90,
    'Token expired',
  ],
  [
    'ex_1Zx5gJ3',
    '09:38:10',
    0,
    'Block the hour',
    'Malik Diallo',
    'Google Calendar',
    'succeeded',
    '2 of 2',
    1.2,
  ],
  [
    'ex_6Bn2kS8',
    '09:37:44',
    0,
    'Deployment alert',
    'Sarah Cohen',
    'Webhook',
    'queued',
    'Waiting for a worker',
  ],
  [
    'ex_3Pm7qA1',
    '09:31:02',
    0,
    'One mail, one task',
    'Malik Diallo',
    'Gmail',
    'failed',
    'Gmail · send limit',
    355,
    'Daily send limit',
  ],
  [
    'ex_9Lc4vE2',
    '09:10:05',
    0,
    'Release published',
    'Léa Martin',
    'Gmail',
    'failed',
    'Gmail · send limit',
    362,
    'Daily send limit',
  ],
  [
    'ex_3Lm8sD1',
    '09:12:00',
    0,
    'Release published',
    'Léa Martin',
    'Discord',
    'succeeded',
    '6 of 6',
    3.3,
  ],
  [
    'ex_5Gh1dF9',
    '08:44:19',
    0,
    'Twitch live',
    'Jules Petit',
    'Twitch',
    'failed',
    'Twitch · token expired',
    88,
    'Token expired',
  ],
  [
    'ex_7Jk3nM4',
    '08:12:40',
    0,
    'Deployment alert',
    'Sarah Cohen',
    'Webhook',
    'failed',
    'Webhook · 500',
    45,
    'The address answers 500',
  ],
  [
    'ex_2Rt8wQ6',
    '18:02:11',
    1,
    'Invoice archive',
    'Sarah Cohen',
    'Gmail',
    'succeeded',
    '2 of 2',
    1.9,
  ],
  [
    'ex_4Yu6eC7',
    '11:47:30',
    3,
    'New follower',
    'Malik Diallo',
    'Twitch',
    'failed',
    'Twitch · token expired',
    91,
    'Token expired',
  ],
  [
    'ex_8Io2rV5',
    '07:20:00',
    12,
    'Meeting notes',
    'Sarah Cohen',
    'Google Calendar',
    'succeeded',
    '3 of 3',
    2.4,
  ],
];

export const runs: readonly Run[] = rows.map(
  ([id, time, day, area, owner, service, state, where, seconds, cause]) => ({
    id,
    time,
    day,
    area,
    owner,
    service,
    mark: (
      {
        Discord: 'Di',
        GitHub: 'Gh',
        Gmail: 'Gm',
        Twitch: 'Tw',
        Webhook: 'Wh',
        'Google Calendar': 'Gc',
      } as Record<string, string>
    )[service] as string,
    state,
    where,
    seconds,
    ...(cause !== undefined && { cause }),
  }),
);

export const duration = (seconds: number | undefined) =>
  seconds === undefined
    ? '—'
    : seconds < 60
      ? `${seconds} s`
      : `${Math.floor(seconds / 60)} min${seconds % 60 ? ` ${seconds % 60}` : ''}`;

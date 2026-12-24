import { CircleAlert, CircleCheck, TriangleAlert } from 'lucide-react';
import type { DropColor } from '../components/ServiceDrop';

export const serviceStates = {
  ok: { label: 'OK', kind: 'ok', icon: CircleCheck },
  degraded: { label: 'Degraded', kind: 'warn', icon: TriangleAlert },
  failing: { label: 'Failing', kind: 'bad', icon: CircleAlert },
} as const;

export interface Service {
  id: string;
  name: string;
  mark: string;
  color: DropColor;
  state: keyof typeof serviceStates;
  users: number | undefined;
  areas: number;
  /** Seconds between two checks; absent for a service that calls us. */
  interval: number | undefined;
  quota: string;
}

export const services: readonly Service[] = [
  ['GitHub', 'Gh', 'cassis', 'ok', 4120, 9814, 120, '5,000 / h'],
  ['Discord', 'Di', 'curacao', 'degraded', 6890, 21402, undefined, '50 / s'],
  ['Google', 'Go', 'mandarine', 'ok', 5230, 8120, 120, '250 / min'],
  ['Microsoft', 'Ms', 'curacao', 'ok', 1904, 2611, 300, '10,000 / 10 min'],
  ['Spotify', 'Sp', 'pistache', 'ok', 2210, 3005, 60, '180 / min'],
  ['Twitch', 'Tw', 'litchi', 'failing', 1892, 214, 60, '800 / min'],
  ['Webhook', 'Wh', 'orgeat', 'ok', undefined, 1760, undefined, '60 / min'],
].map(([name, mark, color, state, users, areas, interval, quota]) => ({
  id: String(name).toLowerCase(),
  name,
  mark,
  color,
  state,
  users,
  areas,
  interval,
  quota,
})) as Service[];

export const every = (seconds: number | undefined) =>
  seconds === undefined
    ? '—'
    : seconds % 60 === 0 && seconds > 60
      ? `${seconds / 60} min`
      : `${seconds} s`;

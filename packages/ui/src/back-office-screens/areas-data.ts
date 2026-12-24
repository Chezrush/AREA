import type { DropColor } from '../components/ServiceDrop';
import type { StatusKind } from '../components/StatusBadge';

export type AreaState = 'active' | 'paused' | 'team';

/** How the state of an AREA is written. */
export const areaStates: Record<AreaState, { label: string; kind: StatusKind }> = {
  active: { label: 'Active', kind: 'ok' },
  paused: { label: 'Paused', kind: 'neutral' },
  team: { label: 'Paused by the team', kind: 'warn' },
};

/** The services of the sample AREAs. */
export const drops: Record<string, { name: string; color: DropColor }> = {
  Gh: { name: 'GitHub', color: 'cassis' },
  If: { name: 'Condition', color: 'litchi' },
  Di: { name: 'Discord', color: 'curacao' },
  Gm: { name: 'Gmail', color: 'grenadine' },
  Gc: { name: 'Google Calendar', color: 'pistache' },
  Td: { name: 'Microsoft To Do', color: 'curacao' },
  Tw: { name: 'Twitch', color: 'litchi' },
  Wh: { name: 'Webhook', color: 'orgeat' },
  Sp: { name: 'Spotify', color: 'pistache' },
};

export interface Area {
  id: string;
  name: string;
  owner: string;
  services: readonly string[];
  state: AreaState;
  /** Shown, such as "14:32 · succeeded". */
  last: string;
  /** Minutes since the last run, to sort by. */
  age: number;
  errors: number;
}

const list: readonly [string, string, string, AreaState, string, number, number][] = [
  ['Release published', 'Léa Martin', 'Gh If Di Gm Gc Td', 'active', '14:32 · succeeded', 10, 0],
  ['Issue triage', 'Léa Martin', 'Gh If Di', 'active', '14:20 · succeeded', 22, 1],
  ['Twitch live', 'Léa Martin', 'Tw Di', 'paused', 'Mon 20:15 · failed', 3900, 3],
  ['Deployment alert', 'Sarah Cohen', 'Wh Di', 'team', 'Yesterday 18:19 · failed', 1210, 4012],
  ['Standup reminder', 'Hugo Bernard', 'Gc Di', 'active', '09:30 · succeeded', 312, 0],
  ['One mail, one task', 'Malik Diallo', 'Gm Td', 'active', '09:10 · failed', 332, 19],
  ['Share your song', 'Emma Girard', 'Sp Di', 'active', 'Yesterday · succeeded', 1500, 0],
  ['Block the hour', 'Malik Diallo', 'Gh Gc', 'active', '08:02 · succeeded', 400, 0],
  ['Invoice archive', 'Sarah Cohen', 'Gm Td', 'active', '07:45 · succeeded', 417, 0],
  ['Playlist of the week', 'Emma Girard', 'Sp Di', 'paused', 'Mon 09:00 · succeeded', 4400, 0],
  ['Review requests', 'Léa Martin', 'Gh Di', 'active', '07:12 · succeeded', 450, 2],
  ['Stock webhook', 'Hugo Bernard', 'Wh Gm', 'team', 'Sun 22:05 · failed', 3600, 860],
  ['Meeting notes', 'Sarah Cohen', 'Gc Td', 'active', '06:30 · succeeded', 492, 0],
  ['New follower', 'Malik Diallo', 'Tw Di', 'active', 'Yesterday · failed', 1600, 7],
  ['Nightly build report', 'Léa Martin', 'Gh Gm', 'active', '05:00 · succeeded', 582, 0],
  ['Birthday message', 'Emma Girard', 'Gc Gm', 'active', 'Yesterday · succeeded', 1700, 0],
];

export const areas: readonly Area[] = list.map(
  ([name, owner, services, state, last, age, errors], index) => ({
    id: `area-${index + 1}`,
    name,
    owner,
    services: services.split(' '),
    state,
    last,
    age,
    errors,
  }),
);

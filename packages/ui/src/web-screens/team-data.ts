import type { AvatarProps } from '../components/Avatar';
import type { FlowStep } from '../components/FlowChain';
import type { Provider } from '../components/ProviderLogo';
import type { Tone } from '../components/tones';

/** Sample data of the team screens. */
export type Role = 'owner' | 'admin' | 'member' | 'reader';
export type Localised = { fr: string; en: string };

export interface Member {
  id: string;
  name: string;
  email: string;
  role: Role;
  color: NonNullable<AvatarProps['color']>;
  last: Localised;
}

export const me = 'lm';

const member = (
  id: string,
  name: string,
  email: string,
  role: Role,
  color: Member['color'],
  fr: string,
  en: string,
): Member => ({ id, name, email: `${email}@example.com`, role, color, last: { fr, en } });

export const members: readonly Member[] = [
  member(me, 'Léa Martin', 'lea', 'owner', 'litchi', 'Maintenant', 'Now'),
  member('hb', 'Hugo Bernard', 'hugo', 'admin', 'pistache', 'Il y a 2 h', '2 h ago'),
  member('ih', 'Inès Haddad', 'ines', 'member', 'mandarine', 'Hier', 'Yesterday'),
  member('tl', 'Tom Lefèvre', 'tom', 'member', 'orgeat', 'Il y a 3 jours', '3 days ago'),
  member('sc', 'Sarah Cohen', 'sarah.cohen', 'member', 'curacao', 'Il y a 5 jours', '5 days ago'),
  member('yk', 'Yanis Kaci', 'yanis', 'reader', 'litchi', 'Il y a 2 semaines', '2 weeks ago'),
  member(
    'am',
    'Anaïs Moreau',
    'anais',
    'reader',
    'pistache',
    'Jamais connectée',
    'Never signed in',
  ),
  member('nb', 'Noé Blanc', 'noe', 'member', 'mandarine', 'Il y a 1 mois', '1 month ago'),
];

export const initialsOf = (name: string) =>
  name
    .split(/[\s-]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase())
    .join('');

export interface Invitation {
  email: string;
  role: Role;
  by: string;
  age: Localised;
  isExpired: boolean;
  days: number;
}

export const invitations: readonly Invitation[] = [
  {
    email: 'marc@studio-lea.example',
    role: 'member',
    by: 'Hugo Bernard',
    age: { fr: 'Il y a 2 jours', en: '2 days ago' },
    isExpired: false,
    days: 5,
  },
  {
    email: 'clara.v@example.com',
    role: 'reader',
    by: 'Léa Martin',
    age: { fr: 'Il y a 8 jours', en: '8 days ago' },
    isExpired: true,
    days: 0,
  },
];

export interface ServiceMark {
  name: string;
  mark: string;
  provider?: Provider;
  color?: Tone;
}

export const serviceMarks = {
  github: { name: 'GitHub', mark: 'Gh', provider: 'github' },
  discord: { name: 'Discord', mark: 'Di', provider: 'discord' },
  twitch: { name: 'Twitch', mark: 'Tw', provider: 'twitch' },
  gmail: { name: 'Gmail', mark: 'Gm', provider: 'gmail' },
  spotify: { name: 'Spotify', mark: 'Sp', provider: 'spotify' },
  microsoft: { name: 'Microsoft To Do', mark: 'Td', provider: 'microsoft' },
  google: { name: 'Google Calendar', mark: 'Gc', provider: 'google' },
  slack: { name: 'Signal', mark: 'Si' },
  webhook: { name: 'Webhook', mark: 'Wh' },
} as const satisfies Record<string, ServiceMark>;

export type ServiceId = keyof typeof serviceMarks;

export const chainOf = (ids: readonly ServiceId[]): FlowStep[] =>
  ids.map((id, i) => ({ id: `${id}-${i}`, ...serviceMarks[id] }));

export type AreaState = 'on' | 'paused' | 'broken';

export interface TeamArea {
  id: string;
  name: Localised;
  by: string;
  edited: Localised;
  services: readonly ServiceId[];
  state: AreaState;
}

const area = (
  id: string,
  fr: string,
  en: string,
  by: string,
  editedFr: string,
  editedEn: string,
  services: readonly ServiceId[],
  state: AreaState = 'on',
): TeamArea => ({
  id,
  name: { fr, en },
  by,
  edited: { fr: editedFr, en: editedEn },
  services,
  state,
});

export const teamAreas: readonly TeamArea[] = [
  area('live', 'Live Twitch du studio', 'Studio live on Twitch', 'hb', 'il y a 2 h', '2 h ago', [
    'twitch',
    'discord',
  ]),
  area('release', 'Publication d’une release', 'Release announcement', me, 'hier', 'yesterday', [
    'github',
    'slack',
    'discord',
    'gmail',
    'google',
    'microsoft',
  ]),
  area('issues', 'Tri des issues', 'Issue triage', 'ih', 'il y a 3 jours', '3 days ago', [
    'github',
    'microsoft',
  ]),
  area(
    'clips',
    'Clips de la semaine',
    'Clips of the week',
    'tl',
    'lundi',
    'Monday',
    ['twitch', 'gmail'],
    'paused',
  ),
  area(
    'followers',
    'Nouveaux abonnés',
    'New followers',
    'sc',
    '12 déc.',
    'Dec 12',
    ['webhook', 'discord'],
    'broken',
  ),
  area('notes', 'Notes de réunion', 'Meeting notes', me, '10 déc.', 'Dec 10', ['google', 'gmail']),
  area('playlist', 'Playlist du studio', 'Studio playlist', 'ih', '9 déc.', 'Dec 9', [
    'spotify',
    'discord',
  ]),
  area('pr', 'Revue de code', 'Code review', 'hb', '8 déc.', 'Dec 8', ['github', 'discord']),
  area('rota', 'Planning des lives', 'Stream planning', me, '7 déc.', 'Dec 7', [
    'google',
    'discord',
  ]),
  area('press', 'Veille presse', 'Press watch', 'nb', '5 déc.', 'Dec 5', ['gmail', 'microsoft']),
  area('deploy', 'Alerte de déploiement', 'Deploy alert', 'hb', '3 déc.', 'Dec 3', [
    'github',
    'gmail',
  ]),
  area('welcome', 'Accueil Discord', 'Discord welcome', 'sc', '1 déc.', 'Dec 1', [
    'discord',
    'gmail',
  ]),
  area('backup', 'Sauvegarde du dépôt', 'Repository backup', me, '28 nov.', 'Nov 28', [
    'github',
    'google',
  ]),
  area('report', 'Bilan du mois', 'Monthly report', 'nb', '25 nov.', 'Nov 25', ['google', 'gmail']),
];

export type Access = 'members' | 'admins';

export interface Connection {
  id: string;
  service: ServiceId;
  account: Localised;
  by: string;
  since: Localised;
  uses: number;
  access: Access;
  isBroken: boolean;
}

const connection = (
  id: string,
  service: ServiceId,
  account: string,
  by: string,
  fr: string,
  en: string,
  uses: number,
  access: Access = 'members',
): Connection => ({
  id,
  service,
  account: { fr: account, en: account },
  by,
  since: { fr, en },
  uses,
  access,
  isBroken: false,
});

export const connections: readonly Connection[] = [
  {
    ...connection('github', 'github', 'studio-lea', 'Hugo Bernard', '2 sept.', 'Sep 2', 3),
    account: { fr: 'studio-lea (organisation)', en: 'studio-lea (organisation)' },
  },
  {
    ...connection('discord', 'discord', 'Studio Léa', 'Léa Martin', '2 sept.', 'Sep 2', 4),
    account: { fr: 'Serveur Studio Léa', en: 'Studio Léa server' },
  },
  connection('twitch', 'twitch', 'studio_lea_live', 'Hugo Bernard', '9 oct.', 'Oct 9', 2, 'admins'),
  connection('gmail', 'gmail', 'contact@studio-lea.example', 'Léa Martin', '14 nov.', 'Nov 14', 2),
  {
    ...connection('webhook', 'webhook', 'nouveaux-abonnes', 'Sarah Cohen', '3 nov.', 'Nov 3', 1),
    isBroken: true,
  },
];

/** Sample AREAs of the screens of `Home`, `AreaDetail`, `History` and `Run`. */
import { useSyncExternalStore } from 'react';
import type { FlowStep } from '../components/FlowChain';
import type { Provider } from '../components/ProviderLogo';
import { ServiceDrop } from '../components/ServiceDrop';
import type { Tone } from '../theme';
import type { Lang } from './frame';

export type AreaId = 'release' | 'issues' | 'twitch' | 'artist';
export type ServiceId = 'gh' | 'if' | 'di' | 'gm' | 'gc' | 'td' | 'tw' | 'sp';

const services: Record<ServiceId, { mark: string; provider?: Provider }> = {
  gh: { mark: 'Gh', provider: 'github' },
  if: { mark: 'Si' },
  di: { mark: 'Di', provider: 'discord' },
  gm: { mark: 'Gm', provider: 'gmail' },
  gc: { mark: 'Gc', provider: 'google' },
  td: { mark: 'Td', provider: 'microsoft' },
  tw: { mark: 'Tw', provider: 'twitch' },
  sp: { mark: 'Sp', provider: 'spotify' },
};

/** The steps of a FlowChain. A condition is written in the language. */
export function chain(ids: readonly ServiceId[], lang: Lang): FlowStep[] {
  return ids.map((id) => ({
    id,
    ...services[id],
    ...(id === 'if' && { mark: lang === 'fr' ? 'Si' : 'If' }),
  }));
}

/** The mark of a service in a row. */
export function Mark({ id, size = 'sm' }: { id: ServiceId; size?: 'sm' | 'md' }) {
  const { mark, provider } = services[id];
  return <ServiceDrop mark={mark} size={size} {...(provider && { provider })} />;
}

interface Step {
  id: ServiceId;
  title: string;
  subtitle: string;
  note?: string;
}

interface Area {
  name: string;
  description: string;
  summary: string;
  meta: string;
  steps: readonly Step[];
}

export const tones: Record<AreaId, Exclude<Tone, 'off'>> = {
  release: 'mandarine',
  issues: 'curacao',
  twitch: 'pistache',
  artist: 'litchi',
};

export const areas: Record<Lang, Record<AreaId, Area>> = {
  fr: {
    release: {
      name: 'Publication d’une\u00a0release',
      description: 'Quand une release sort sur GitHub, l’équipe est prévenue partout.',
      summary:
        'GitHub, puis une condition, Discord, Gmail, Google Calendar et Microsoft To Do, étape 4 en cours',
      meta: 'Étape 4 sur 6 · Gmail',
      steps: [
        { id: 'gh', title: 'Une release est publiée', subtitle: 'GitHub' },
        {
          id: 'if',
          title: 'Ce n’est pas une préversion',
          subtitle: 'Condition',
          note: 'Sinon : rien, l’AREA s’arrête là.',
        },
        { id: 'di', title: 'Message dans #annonces', subtitle: 'Discord' },
        { id: 'gm', title: 'Mail aux testeurs', subtitle: 'Gmail' },
        { id: 'gc', title: 'Événement « Déploiement »', subtitle: 'Google Calendar' },
        { id: 'td', title: 'Tâche « Vérifier la prod »', subtitle: 'Microsoft To Do' },
      ],
    },
    issues: {
      name: 'Tri des issues',
      description: 'Les issues qui parlent de crash partent dans #bugs, avec l’étiquette « bug ».',
      summary: 'GitHub, puis une condition, Discord et GitHub',
      meta: 'GitHub, il y a 12 min',
      steps: [
        { id: 'gh', title: 'Une issue est ouverte', subtitle: 'GitHub' },
        { id: 'if', title: 'Le titre contient « crash »', subtitle: 'Condition' },
        { id: 'di', title: 'Message dans #bugs', subtitle: 'Discord' },
        { id: 'gh', title: 'Ajouter l’étiquette « bug »', subtitle: 'GitHub' },
      ],
    },
    twitch: {
      name: 'Live Twitch',
      description: 'Quand le live commence, un message part dans #lives.',
      summary: 'Twitch, puis Discord',
      meta: 'Twitch, dimanche',
      steps: [
        { id: 'tw', title: 'Un live commence', subtitle: 'Twitch' },
        { id: 'di', title: 'Message dans #lives', subtitle: 'Discord' },
      ],
    },
    artist: {
      name: 'Mon artiste du moment',
      description: 'Le titre le plus écouté de la semaine est partagé avec les amis.',
      summary: 'Spotify, puis Discord',
      meta: 'Spotify, hier',
      steps: [
        { id: 'sp', title: 'Un titre revient en boucle', subtitle: 'Spotify' },
        { id: 'di', title: 'Message dans #musique', subtitle: 'Discord' },
      ],
    },
  },
  en: {
    release: {
      name: 'Publish a release',
      description: 'When a release ships on GitHub, the team hears about it everywhere.',
      summary:
        'GitHub, then a condition, Discord, Gmail, Google Calendar and Microsoft To Do, step 4 running',
      meta: 'Step 4 of 6 · Gmail',
      steps: [
        { id: 'gh', title: 'A release is published', subtitle: 'GitHub' },
        {
          id: 'if',
          title: 'It is not a pre-release',
          subtitle: 'Condition',
          note: 'Otherwise: nothing, the AREA stops there.',
        },
        { id: 'di', title: 'Message in #announcements', subtitle: 'Discord' },
        { id: 'gm', title: 'Email to the testers', subtitle: 'Gmail' },
        { id: 'gc', title: '“Deployment” event', subtitle: 'Google Calendar' },
        { id: 'td', title: '“Check production” task', subtitle: 'Microsoft To Do' },
      ],
    },
    issues: {
      name: 'Issue triage',
      description: 'Issues about a crash go to #bugs, with the “bug” label.',
      summary: 'GitHub, then a condition, Discord and GitHub',
      meta: 'GitHub, 12 min ago',
      steps: [
        { id: 'gh', title: 'An issue is opened', subtitle: 'GitHub' },
        { id: 'if', title: 'The title contains “crash”', subtitle: 'Condition' },
        { id: 'di', title: 'Message in #bugs', subtitle: 'Discord' },
        { id: 'gh', title: 'Add the “bug” label', subtitle: 'GitHub' },
      ],
    },
    twitch: {
      name: 'Twitch live',
      description: 'When the stream starts, a message goes to #lives.',
      summary: 'Twitch, then Discord',
      meta: 'Twitch, Sunday',
      steps: [
        { id: 'tw', title: 'A stream starts', subtitle: 'Twitch' },
        { id: 'di', title: 'Message in #lives', subtitle: 'Discord' },
      ],
    },
    artist: {
      name: 'My artist right now',
      description: 'The most played track of the week is shared with friends.',
      summary: 'Spotify, then Discord',
      meta: 'Spotify, yesterday',
      steps: [
        { id: 'sp', title: 'A track is on repeat', subtitle: 'Spotify' },
        { id: 'di', title: 'Message in #music', subtitle: 'Discord' },
      ],
    },
  },
};

interface Session {
  paused: Record<AreaId, boolean>;
  /** The AREA that `AreaDetail` shows. */
  opened: AreaId;
}

const start: Session = {
  paused: { release: false, issues: false, twitch: false, artist: true },
  opened: 'release',
};
let session = start;
const listeners = new Set<() => void>();

function change(next: Partial<Session>) {
  session = { ...session, ...next };
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** What the screens share: a switch moved on one shows on the others. */
export function useSession() {
  const value = useSyncExternalStore(
    subscribe,
    () => session,
    () => session,
  );
  return {
    ...value,
    setActive: (id: AreaId, isActive: boolean) =>
      change({ paused: { ...session.paused, [id]: !isActive } }),
    open: (id: AreaId) => change({ opened: id }),
  };
}

/** For a test that must start from the sample. */
export const resetSession = () => change(start);

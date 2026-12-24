/** Sample services of the screens `Services` and `Store`. */
import { useSyncExternalStore } from 'react';
import type { Provider } from '../components/ProviderLogo';
import { ServiceDrop } from '../components/ServiceDrop';
import type { AreaId } from './area-sample';
import type { Lang } from './frame';

export type AccountId = 'github' | 'discord' | 'google' | 'microsoft' | 'spotify';

interface Account {
  name: string;
  mark: string;
  provider: Provider;
  /** The account that is linked, as written under the name. */
  account: Record<Lang, string>;
  /** What AREA reads or does there, in a few words. */
  uses: Record<Lang, string>;
  since: Record<Lang, string>;
  can: Record<Lang, readonly string[]>;
  areas: readonly AreaId[];
}

export const accounts: Record<AccountId, Account> = {
  github: {
    name: 'GitHub',
    mark: 'Gh',
    provider: 'github',
    account: { fr: 'lea-martin', en: 'lea-martin' },
    uses: { fr: 'Dépôts, releases, issues', en: 'Repositories, releases, issues' },
    since: { fr: 'depuis le 2 septembre', en: 'since 2 September' },
    can: {
      fr: ['Voir tes releases et tes issues', 'Ajouter une étiquette à une issue'],
      en: ['See your releases and issues', 'Add a label to an issue'],
    },
    areas: ['release', 'issues'],
  },
  discord: {
    name: 'Discord',
    mark: 'Di',
    provider: 'discord',
    account: { fr: 'Léa · serveur Studio', en: 'Léa · Studio server' },
    uses: { fr: 'Messages dans tes salons', en: 'Messages in your channels' },
    since: { fr: 'depuis le 2 septembre', en: 'since 2 September' },
    can: {
      fr: ['Envoyer des messages dans les salons que tu choisis', 'Lire la liste des salons'],
      en: ['Send messages in the channels you choose', 'Read the list of channels'],
    },
    areas: ['release', 'issues', 'twitch', 'artist'],
  },
  google: {
    name: 'Google',
    mark: 'Go',
    provider: 'google',
    account: { fr: 'lea@example.com', en: 'lea@example.com' },
    uses: { fr: 'Gmail et Agenda', en: 'Gmail and Calendar' },
    since: { fr: 'depuis le 4 octobre', en: 'since 4 October' },
    can: {
      fr: ['Envoyer un mail en ton nom', 'Créer des événements dans ton agenda'],
      en: ['Send an email in your name', 'Create events in your calendar'],
    },
    areas: ['release'],
  },
  microsoft: {
    name: 'Microsoft',
    mark: 'Ms',
    provider: 'microsoft',
    account: { fr: 'lea@example.com', en: 'lea@example.com' },
    uses: { fr: 'To Do', en: 'To Do' },
    since: { fr: 'depuis le 4 octobre', en: 'since 4 October' },
    can: {
      fr: ['Ajouter des tâches dans To Do'],
      en: ['Add tasks in To Do'],
    },
    areas: ['release'],
  },
  spotify: {
    name: 'Spotify',
    mark: 'Sp',
    provider: 'spotify',
    account: { fr: 'lea.m', en: 'lea.m' },
    uses: { fr: 'Ce que tu écoutes', en: 'What you listen to' },
    since: { fr: 'depuis le 12 novembre', en: 'since 12 November' },
    can: {
      fr: ['Voir les titres que tu écoutes le plus'],
      en: ['See the tracks you play the most'],
    },
    areas: ['artist'],
  },
};

export const accountIds = Object.keys(accounts) as AccountId[];

/** The AREAs that use Twitch. */
export const usesTwitch: readonly AreaId[] = ['twitch'];

/** The mark of a linked service. It is decorative. */
export function AccountDrop({ id, size = 'sm' }: { id: AccountId; size?: 'sm' | 'md' | 'lg' }) {
  const { mark, provider } = accounts[id];
  return <ServiceDrop mark={mark} provider={provider} size={size} />;
}

let isTwitchConnected = false;
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function setTwitchConnected(value: boolean) {
  isTwitchConnected = value;
  for (const listener of listeners) listener();
}

/** Reconnecting on one screen shows on the other. */
export function useTwitchConnected() {
  return useSyncExternalStore(
    subscribe,
    () => isTwitchConnected,
    () => isTwitchConnected,
  );
}

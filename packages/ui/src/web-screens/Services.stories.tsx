import type { Meta, StoryObj } from '@storybook/react-vite';
import { ArrowLeftRight, CircleCheck, Plus, RefreshCw, Store, Unplug, WifiOff } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from '../components/Button';
import { CardGrid } from '../components/CardGrid';
import { Chip } from '../components/Chip';
import { Dialog } from '../components/Dialog';
import { EmptyState } from '../components/EmptyState';
import { Heading } from '../components/Heading';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { Panel } from '../components/Panel';
import { PointList } from '../components/PointList';
import type { Provider } from '../components/ProviderLogo';
import { ServiceCard } from '../components/ServiceCard';
import { ServiceDrop } from '../components/ServiceDrop';
import { ServiceRow } from '../components/ServiceRow';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { createToasts, ToastRegion } from '../components/Toast';
import type { Tone } from '../components/tones';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Mes services',
    intro: 'Les comptes qu’AREA utilise pour toi, et ce qu’il a le droit d’y faire.',
    add: 'Ajouter un service',
    reconnectTitle: 'À reconnecter',
    connected: 'Connectés',
    available: 'Disponibles',
    badge: 'Connecté',
    can: 'Ce qu’AREA peut faire',
    one: (n: number) => (n === 1 ? '1 AREA en dépend' : `${n} AREA en dépendent`),
    none: 'Aucun AREA n’en dépend',
    change: 'Changer de compte',
    disconnect: 'Déconnecter',
    reconnect: 'Reconnecter',
    connecting: 'Connexion en cours…',
    connect: 'Ajouter',
    removed: 'Twitch a retiré l’accès le 14 décembre. « Live Twitch » est en pause en attendant.',
    webhook: 'Reçoit ou envoie une requête web. Aucun compte à relier.',
    all: 'Tous les services du Store',
    allBody: 'On connecte un compte, on n’installe jamais de code.',
    dialog: (name: string) => `Déconnecter ${name} ?`,
    lose: 'AREA n’aura plus accès au compte',
    pause: (n: number) =>
      n === 1
        ? 'Cet AREA en dépend et sera mis en pause :'
        : `Ces ${n} AREA en dépendent et seront mis en pause :`,
    noPause: 'Aucun AREA n’en dépend.',
    kept: (name: string) =>
      `Leur réglage et leur historique sont gardés. Reconnecte ${name} quand tu veux pour les relancer.`,
    cancel: 'Annuler',
    confirm: 'Déconnecter et mettre en pause',
    disconnected: (name: string) => `${name} est déconnecté.`,
    reconnected: (name: string) => `${name} est connecté.`,
    switching: (name: string) => `Tu vas choisir un autre compte chez ${name}.`,
    notifications: 'Messages',
    close: 'Fermer',
    emptyTitle: 'Aucun service relié',
    emptyBody:
      'Relie GitHub, Discord ou Google pour que tes AREA puissent agir. Tu vois toujours ce qu’AREA a le droit de faire, et tu peux tout retirer.',
    see: 'Voir les services',
    loading: 'Chargement de tes services',
    errorTitle: 'Tes services ne se sont pas chargés',
    errorBody: 'Le serveur n’a pas répondu. Tes comptes restent reliés.',
    offlineTitle: 'Connexion perdue',
    offlineBody:
      'Tu vois ce qui était affiché à 14:32. Rien ne peut être modifié tant que la connexion n’est pas revenue. On réessaie toutes les 10 secondes.',
    retry: 'Réessayer',
  },
  en: {
    title: 'My services',
    intro: 'The accounts AREA uses for you, and what it may do there.',
    add: 'Add a service',
    reconnectTitle: 'To reconnect',
    connected: 'Connected',
    available: 'Available',
    badge: 'Connected',
    can: 'What AREA can do',
    one: (n: number) => (n === 1 ? '1 AREA depends on it' : `${n} AREAs depend on it`),
    none: 'No AREA depends on it',
    change: 'Change account',
    disconnect: 'Disconnect',
    reconnect: 'Reconnect',
    connecting: 'Connecting…',
    connect: 'Add',
    removed: 'Twitch removed the access on 14 December. “Twitch live alert” is paused meanwhile.',
    webhook: 'Receives or sends a web request. No account to link.',
    all: 'Every service of the Store',
    allBody: 'You connect an account, you never install code.',
    dialog: (name: string) => `Disconnect ${name}?`,
    lose: 'AREA will no longer access the account',
    pause: (n: number) =>
      n === 1
        ? 'This AREA depends on it and will be paused:'
        : `These ${n} AREAs depend on it and will be paused:`,
    noPause: 'No AREA depends on it.',
    kept: (name: string) =>
      `Their settings and history are kept. Reconnect ${name} whenever you want to start them again.`,
    cancel: 'Cancel',
    confirm: 'Disconnect and pause',
    disconnected: (name: string) => `${name} is disconnected.`,
    reconnected: (name: string) => `${name} is connected.`,
    switching: (name: string) => `You will pick another account at ${name}.`,
    notifications: 'Messages',
    close: 'Close',
    emptyTitle: 'No service linked',
    emptyBody:
      'Link GitHub, Discord or Google so that your AREAs can act. You always see what AREA may do, and you can remove everything.',
    see: 'See the services',
    loading: 'Loading your services',
    errorTitle: 'Your services did not load',
    errorBody: 'The server did not answer. Your accounts stay linked.',
    offlineTitle: 'Connection lost',
    offlineBody:
      'You see what was shown at 2:32 PM. Nothing can be changed until the connection is back. We try again every 10 seconds.',
    retry: 'Try again',
  },
};

const areas = {
  release: {
    name: { fr: 'Publication d’une release', en: 'Release announcement' },
    color: 'mandarine',
  },
  issues: { name: { fr: 'Tri des issues', en: 'Issue triage' }, color: 'curacao' },
  live: { name: { fr: 'Live Twitch', en: 'Twitch live alert' }, color: 'grenadine' },
  artist: { name: { fr: 'Mon artiste du moment', en: 'My artist right now' }, color: 'litchi' },
} as const satisfies Record<string, { name: Record<WebLang, string>; color: Tone }>;

interface Service {
  id: string;
  name: string;
  mark: string;
  provider?: Provider;
  account: string;
  since: Record<WebLang, string>;
  can: readonly Record<WebLang, string>[];
  areas: readonly (keyof typeof areas)[];
}

const pair = (fr: string, en: string) => ({ fr, en });

const services: readonly Service[] = [
  {
    id: 'github',
    name: 'GitHub',
    mark: 'Gh',
    provider: 'github',
    account: 'lea-martin',
    since: pair('Depuis le 2 septembre', 'Since 2 September'),
    can: [
      pair('Lire tes dépôts et leurs releases', 'Read your repositories and their releases'),
      pair('Lire et commenter les issues', 'Read and comment the issues'),
      pair('Ajouter des étiquettes aux issues', 'Add labels to the issues'),
    ],
    areas: ['release', 'issues'],
  },
  {
    id: 'discord',
    name: 'Discord',
    mark: 'Di',
    provider: 'discord',
    account: 'Léa · serveur Studio',
    since: pair('Depuis le 2 septembre', 'Since 2 September'),
    can: [
      pair(
        'Envoyer des messages dans les salons que tu choisis',
        'Send messages in the channels you pick',
      ),
      pair('Lire la liste des salons', 'Read the list of channels'),
    ],
    areas: ['release', 'issues', 'live', 'artist'],
  },
  {
    id: 'google',
    name: 'Google',
    mark: 'Go',
    provider: 'google',
    account: 'lea@example.com',
    since: pair('Depuis le 5 septembre', 'Since 5 September'),
    can: [
      pair('Gmail : envoyer des mails en ton nom', 'Gmail: send mails in your name'),
      pair('Agenda : créer et modifier des événements', 'Calendar: create and change events'),
    ],
    areas: ['release'],
  },
  {
    id: 'microsoft',
    name: 'Microsoft',
    mark: 'Ms',
    provider: 'microsoft',
    account: 'lea@example.com',
    since: pair('Depuis le 9 octobre', 'Since 9 October'),
    can: [pair('To Do : créer des tâches dans tes listes', 'To Do: create tasks in your lists')],
    areas: ['release'],
  },
  {
    id: 'spotify',
    name: 'Spotify',
    mark: 'Sp',
    provider: 'spotify',
    account: 'lea.m',
    since: pair('Depuis le 21 novembre', 'Since 21 November'),
    can: [pair('Voir ce que tu écoutes', 'See what you listen to')],
    areas: ['artist'],
  },
  {
    id: 'twitch',
    name: 'Twitch',
    mark: 'Tw',
    provider: 'twitch',
    account: 'lea_live',
    since: pair('Depuis aujourd’hui', 'Since today'),
    can: [pair('Savoir quand une chaîne passe en direct', 'Know when a channel goes live')],
    areas: ['live'],
  },
  {
    id: 'webhook',
    name: 'Webhook',
    mark: 'Wh',
    account: 'https://hooks.example.com/lea',
    since: pair('Depuis aujourd’hui', 'Since today'),
    can: [pair('Recevoir et envoyer des requêtes web', 'Receive and send web requests')],
    areas: [],
  },
];

const toasts = createToasts();

export interface ServicesProps {
  data?: 'list' | 'empty' | 'loading' | 'error' | 'offline';
  /** The service whose disconnection is being asked at the start. */
  asking?: string;
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function Services({ data = 'list', asking, lang: forced, onNavigate }: ServicesProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [state, setState] = useState(data);
  const [linked, setLinked] = useState<string[]>([
    'github',
    'discord',
    'google',
    'microsoft',
    'spotify',
  ]);
  const [expired, setExpired] = useState(true);
  const [connecting, setConnecting] = useState<string>();
  const [leaving, setLeaving] = useState(services.find((service) => service.id === asking));

  const link = (service: Service) => {
    setLinked((all) => [...all, service.id]);
    if (service.id === 'twitch') setExpired(false);
    toasts.show({ kind: 'success', message: t.reconnected(service.name) });
  };

  // The authorisation at the provider takes a moment.
  useEffect(() => {
    if (connecting === undefined) return;
    const done = setTimeout(() => {
      const service = services.find((found) => found.id === connecting);
      setConnecting(undefined);
      if (service) link(service);
    }, 1200);
    return () => clearTimeout(done);
  });

  const connected = services.filter((service) => linked.includes(service.id));
  const toReconnect = services.filter((service) => service.id === 'twitch' && expired);
  const available = services.filter(
    (service) => !linked.includes(service.id) && !toReconnect.includes(service),
  );
  const drop = (service: Service) => (
    <ServiceDrop
      mark={service.mark}
      size="lg"
      color="orgeat"
      {...(service.provider && { provider: service.provider })}
    />
  );

  const list = (
    <>
      {toReconnect.map((service) => (
        <section key={service.id} className="flex flex-col gap-3">
          <Heading level={2} size="section">
            {t.reconnectTitle}
          </Heading>
          <Panel
            level={3}
            size="poster"
            tone="grenadine"
            title={service.name}
            leading={drop(service)}
            actions={
              <Button
                variant="ink"
                size="sm"
                label={connecting === service.id ? t.connecting : `${t.reconnect} ${service.name}`}
                isDisabled={connecting !== undefined}
                onPress={() => setConnecting(service.id)}
              />
            }
          >
            <p>
              {service.account} · {t.removed}
            </p>
          </Panel>
        </section>
      ))}
      {connected.length > 0 && (
        <section className="flex flex-col gap-3">
          <Heading level={2} size="section">
            {t.connected}
          </Heading>
          <CardGrid size="lg">
            {connected.map((service) => (
              <ServiceCard
                key={service.id}
                name={service.name}
                mark={drop(service)}
                account={service.account}
                detail={service.since[lang]}
                status={<StatusBadge kind="ok" icon={CircleCheck} label={t.badge} />}
                actions={
                  <>
                    <Button
                      variant="soft"
                      size="sm"
                      icon={ArrowLeftRight}
                      label={t.change}
                      onPress={() => toasts.show({ message: t.switching(service.name) })}
                    />
                    <Button
                      variant="quiet"
                      size="sm"
                      icon={Unplug}
                      label={t.disconnect}
                      onPress={() => setLeaving(service)}
                    />
                  </>
                }
              >
                <PointList
                  title={t.can}
                  points={service.can.map((can) => ({
                    id: can.en,
                    text: can[lang],
                    marker: 'check',
                  }))}
                />
                <div>
                  <p className="mb-2 type-caption text-ink-2">
                    {service.areas.length === 0 ? t.none : t.one(service.areas.length)}
                  </p>
                  <ul className="flex flex-wrap gap-2">
                    {service.areas.map((id) => (
                      <li key={id}>
                        <Chip
                          variant="soft"
                          isLarge
                          href={webHref('builder')}
                          label={areas[id].name[lang]}
                        />
                      </li>
                    ))}
                  </ul>
                </div>
              </ServiceCard>
            ))}
          </CardGrid>
        </section>
      )}
      <section className="flex flex-col gap-3">
        <Heading level={2} size="section">
          {t.available}
        </Heading>
        <CardGrid size="lg">
          {available.map((service) => (
            <ServiceCard
              key={service.id}
              name={service.name}
              mark={drop(service)}
              account={service.id === 'webhook' ? t.webhook : (service.can[0]?.[lang] ?? '')}
              actions={
                <Button
                  size="sm"
                  icon={Plus}
                  label={
                    connecting === service.id
                      ? t.connecting
                      : available.length === 1
                        ? t.connect
                        : `${t.connect} ${service.name}`
                  }
                  isDisabled={connecting !== undefined}
                  onPress={() => setConnecting(service.id)}
                />
              }
            />
          ))}
          <ServiceRow
            name={t.all}
            detail={t.allBody}
            mark={<ServiceDrop mark="" icon={Store} size="lg" />}
            href={webHref('store')}
            isOutlined
          />
        </CardGrid>
      </section>
    </>
  );

  return (
    <WebFrame current="services" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader title={t.title} intro={t.intro} />
      <div>
        <Button size="sm" icon={Plus} label={t.add} href={webHref('store')} />
      </div>
      {state === 'loading' && (
        <div aria-busy="true" className="flex flex-col gap-4">
          <p role="status" className="sr-only">
            {t.loading}
          </p>
          <Skeleton rows={4} height="item" />
        </div>
      )}
      {state === 'error' && (
        <Notice
          kind="danger"
          title={t.errorTitle}
          body={t.errorBody}
          action={<Button icon={RefreshCw} label={t.retry} onPress={() => setState('list')} />}
        />
      )}
      {state === 'empty' && (
        <EmptyState
          title={t.emptyTitle}
          body={t.emptyBody}
          action={<Button size="sm" icon={Store} label={t.see} href={webHref('store')} />}
        />
      )}
      {state === 'offline' && (
        <Notice
          kind="warning"
          icon={WifiOff}
          title={t.offlineTitle}
          body={t.offlineBody}
          action={
            <Button
              variant="soft"
              size="sm"
              icon={RefreshCw}
              label={t.retry}
              onPress={() => setState('list')}
            />
          }
        />
      )}
      {(state === 'list' || state === 'offline') && (
        <Stale isStale={state === 'offline'}>{list}</Stale>
      )}
      {leaving && (
        <Dialog
          isOpen
          isDanger
          icon={Unplug}
          title={t.dialog(leaving.name)}
          onOpenChange={() => setLeaving(undefined)}
          actions={
            <>
              <Button
                variant="soft"
                size="sm"
                label={t.cancel}
                onPress={() => setLeaving(undefined)}
              />
              <Button
                variant="danger"
                size="sm"
                icon={Unplug}
                label={leaving.areas.length > 0 ? t.confirm : t.disconnect}
                onPress={() => {
                  setLinked((all) => all.filter((id) => id !== leaving.id));
                  setLeaving(undefined);
                  toasts.show({ message: t.disconnected(leaving.name) });
                }}
              />
            </>
          }
        >
          <p className="type-body">
            {t.lose} <strong>{leaving.account}</strong>.{' '}
            {leaving.areas.length > 0 ? t.pause(leaving.areas.length) : t.noPause}
          </p>
          {leaving.areas.length > 0 && (
            <>
              <ul className="flex flex-col gap-[10px]">
                {leaving.areas.map((id) => (
                  <li key={id} className="flex items-center gap-3 type-body-strong">
                    <ServiceDrop mark="" size="sm" color={areas[id].color} />
                    {areas[id].name[lang]}
                  </li>
                ))}
              </ul>
              <Text tone="muted">{t.kept(leaving.name)}</Text>
            </>
          )}
        </Dialog>
      )}
      <ToastRegion toasts={toasts} label={t.notifications} closeLabel={t.close} />
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/Services', excludeStories: ['Services'], ...webMeta };

export default meta;

export const Default: StoryObj<ServicesProps> = { render: (args) => <Services {...args} /> };
export const Disconnect: StoryObj = { render: () => <Services asking="github" /> };
export const Empty: StoryObj = { render: () => <Services data="empty" /> };
export const Loading: StoryObj = { render: () => <Services data="loading" /> };
export const Failed: StoryObj = { render: () => <Services data="error" /> };
export const Offline: StoryObj = { render: () => <Services data="offline" /> };
export const English: StoryObj = { render: () => <Services lang="en" /> };
export const Phone: StoryObj = { render: () => <Services />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <Services />, ...atWidth('phone320') };
export const Tablet: StoryObj = { render: () => <Services />, ...atWidth('tablet820') };

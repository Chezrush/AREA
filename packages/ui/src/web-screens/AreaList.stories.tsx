import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  CircleCheck,
  CirclePause,
  LoaderCircle,
  Plus,
  RefreshCw,
  Store,
  Unplug,
  WifiOff,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { AreaCard, AreaStack } from '../components/AreaCard';
import { Button } from '../components/Button';
import { EmptyState } from '../components/EmptyState';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { PosterTitle } from '../components/PosterTitle';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import type { Tone } from '../components/tones';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Mes AREA',
    create: 'Créer un AREA',
    search: 'Rechercher',
    placeholder: 'Nom, service ou salon',
    clear: 'Effacer',
    state: 'État',
    all: 'Tous',
    active: 'Actifs',
    paused: 'En pause',
    reconnect: 'À reconnecter',
    list: 'Tous les AREA',
    on: 'Actif',
    off: 'En pause',
    running: 'En cours',
    enable: 'Activer',
    ifYes: 'si oui',
    ifBug: 'si bug',
    otherwise: 'sinon',
    reconnected: 'Reconnecté à l’instant',
    stopped: 'Arrêtée à l’étape 4',
    notice: 'Twitch demande une nouvelle autorisation. Tes alertes reprendront dès que c’est fait.',
    reconnectTwitch: 'Reconnecter Twitch',
    connecting: 'Connexion en cours…',
    noneTitle: 'Aucun AREA ne correspond',
    noneBody: 'Essaie un autre mot, ou affiche tous les états.',
    reset: 'Effacer la recherche et le filtre',
    motto: 'Quand ceci arrive,\nfais cela.',
    emptyBody:
      'Tu n’as pas encore d’AREA. Pars d’un modèle du Store et change ce que tu veux, ou construis le tien étape par étape.',
    browse: 'Parcourir le Store',
    link: 'Relier un service',
    loading: 'Chargement de tes AREA',
    errorTitle: 'Tes AREA ne se sont pas chargés',
    errorBody: 'Le serveur n’a pas répondu. Tes AREA continuent de tourner.',
    offlineTitle: 'Connexion perdue',
    offlineBody:
      'Tu vois ce qui était affiché à 14:32. Rien ne peut être modifié tant que la connexion n’est pas revenue.',
    retry: 'Réessayer',
  },
  en: {
    title: 'My AREAs',
    create: 'Create an AREA',
    search: 'Search',
    placeholder: 'Name, service or channel',
    clear: 'Clear',
    state: 'State',
    all: 'All',
    active: 'On',
    paused: 'Paused',
    reconnect: 'Reconnect needed',
    list: 'All AREAs',
    on: 'On',
    off: 'Paused',
    running: 'Running',
    enable: 'Turn on',
    ifYes: 'if yes',
    ifBug: 'if bug',
    otherwise: 'else',
    reconnected: 'Reconnected just now',
    stopped: 'Stopped at step 4',
    notice: 'Twitch asks for a new authorisation. Your alerts resume as soon as it is done.',
    reconnectTwitch: 'Reconnect Twitch',
    connecting: 'Connecting…',
    noneTitle: 'No AREA matches',
    noneBody: 'Try another word, or show every state.',
    reset: 'Clear the search and the filter',
    motto: 'When this happens,\ndo that.',
    emptyBody:
      'You have no AREA yet. Start from a template of the Store and change what you like, or build your own step by step.',
    browse: 'Browse the Store',
    link: 'Link a service',
    loading: 'Loading your AREAs',
    errorTitle: 'Your AREAs did not load',
    errorBody: 'The server did not answer. Your AREAs keep running.',
    offlineTitle: 'Connection lost',
    offlineBody:
      'You see what was shown at 2:32 PM. Nothing can be changed until the connection is back.',
    retry: 'Try again',
  },
};

type Words = (typeof words)['fr'];

type Service = 'twitch' | 'discord' | 'github' | 'gmail' | 'gcal' | 'todo' | 'spotify';

const services: Record<Service, { name: string } & Omit<FlowStep, 'id' | 'name'>> = {
  twitch: { name: 'Twitch', mark: 'Tw', provider: 'twitch' },
  discord: { name: 'Discord', mark: 'Di', provider: 'discord' },
  github: { name: 'GitHub', mark: 'Gh', provider: 'github' },
  gmail: { name: 'Gmail', mark: 'Gm', provider: 'gmail' },
  gcal: { name: 'Google Calendar', mark: 'Gc' },
  todo: { name: 'Microsoft To Do', mark: 'Td' },
  spotify: { name: 'Spotify', mark: 'Sp', provider: 'spotify' },
};

interface Area {
  id: 'live' | 'release' | 'issues' | 'artist';
  name: Record<WebLang, string>;
  sentence: Record<WebLang, string>;
  chain: readonly (readonly [Service, ('ifYes' | 'ifBug' | 'otherwise')?])[];
  tone: Tone;
  last: Record<WebLang, string>;
  /** Index of the step running now. */
  running?: number;
}

const areas: readonly Area[] = [
  {
    id: 'live',
    name: { fr: 'Live Twitch', en: 'Twitch live alert' },
    sentence: {
      fr: 'Quand une chaîne passe en direct, préviens-moi sur Discord',
      en: 'When a channel goes live, let me know on Discord',
    },
    chain: [['twitch'], ['discord']],
    tone: 'pistache',
    last: { fr: 'Lundi à 20:15 · Échouée', en: 'Monday 8:15 PM · Failed' },
  },
  {
    id: 'release',
    name: { fr: 'Publication d’une release', en: 'Release announcement' },
    sentence: {
      fr: 'Quand une release est publiée, préviens l’équipe',
      en: 'When a release is published, tell the team',
    },
    chain: [['github'], ['discord', 'ifYes'], ['gmail'], ['gcal'], ['todo']],
    tone: 'mandarine',
    last: { fr: 'Étape 4 sur 6 · 14:32', en: 'Step 4 of 6 · 2:32 PM' },
    running: 2,
  },
  {
    id: 'issues',
    name: { fr: 'Tri des issues', en: 'Issue triage' },
    sentence: {
      fr: 'Quand une issue arrive, envoie-la dans le bon salon',
      en: 'When an issue comes in, send it to the right channel',
    },
    chain: [['github'], ['discord', 'ifBug'], ['github'], ['discord', 'otherwise']],
    tone: 'curacao',
    last: { fr: 'Il y a 12 min · Réussie', en: '12 min ago · Succeeded' },
  },
  {
    id: 'artist',
    name: { fr: 'Mon artiste du moment', en: 'My artist right now' },
    sentence: {
      fr: 'Quand je lance un titre de mon artiste, partage-le',
      en: 'When I play a song by my artist, share it',
    },
    chain: [['spotify'], ['discord']],
    tone: 'litchi',
    last: { fr: 'Hier à 18:04 · Réussie', en: 'Yesterday 6:04 PM · Succeeded' },
  },
];

type Link = 'broken' | 'connecting' | 'linked';
type Filter = 'all' | 'active' | 'paused' | 'reconnect';

const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

function Card({
  area,
  lang,
  isOn,
  onToggle,
  link,
  onReconnect,
}: {
  area: Area;
  lang: WebLang;
  isOn: boolean;
  onToggle: (isOn: boolean) => void;
  link: Link;
  onReconnect: () => void;
}) {
  const t: Words = words[lang];
  const isLive = area.id === 'live';
  const isBroken = isLive && link !== 'linked';
  const active = isOn && !isBroken ? area.running : undefined;
  const steps = area.chain.map(([key], i) => ({ id: `${key}-${i}`, ...services[key] }));
  const names = area.chain
    .map(([key, when]) => (when ? `${t[when]} : ` : '') + services[key].name)
    .join(' → ');

  const status = isBroken ? (
    <StatusBadge kind="bad" icon={Unplug} label={t.reconnect} />
  ) : active !== undefined ? (
    <StatusBadge kind="live" icon={LoaderCircle} label={t.running} />
  ) : isOn ? (
    <StatusBadge kind="neutral" icon={CircleCheck} label={t.on} />
  ) : (
    <StatusBadge kind="neutral" icon={CirclePause} label={t.off} />
  );
  const last =
    isLive && link === 'linked'
      ? t.reconnected
      : area.running !== undefined && !isOn
        ? t.stopped
        : area.last[lang];

  return (
    <AreaCard
      name={area.name[lang]}
      href={webHref('builder')}
      tone={area.tone}
      description={area.sentence[lang]}
      services={names}
      isPaused={!isOn}
      needsAction={isBroken}
      status={status}
      meta={last}
      chain={
        <FlowChain
          steps={steps}
          summary={names}
          isOff={!isOn && !isBroken}
          {...(active !== undefined && { activeIndex: active })}
          {...(isLive && {
            isDisconnected: link !== 'linked',
            isConnecting: link === 'connecting',
          })}
        />
      }
      actions={
        <Switch label={`${t.enable} ${area.name[lang]}`} isSelected={isOn} onChange={onToggle} />
      }
      {...(isBroken && {
        notice: t.notice,
        callToAction: (
          <Button
            variant="ink"
            size="sm"
            label={link === 'connecting' ? t.connecting : t.reconnectTwitch}
            isDisabled={link === 'connecting'}
            onPress={onReconnect}
          />
        ),
      })}
    />
  );
}

export interface AreaListProps {
  data?: 'list' | 'empty' | 'loading' | 'error' | 'offline';
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function AreaList({ data = 'list', lang: forced, onNavigate }: AreaListProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [state, setState] = useState(data);
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<Filter>('all');
  const [isOn, setOn] = useState<Record<Area['id'], boolean>>({
    live: true,
    release: true,
    issues: true,
    artist: false,
  });
  const [link, setLink] = useState<Link>('broken');

  // The authorisation at Twitch takes a moment.
  useEffect(() => {
    if (link !== 'connecting') return;
    const done = setTimeout(() => setLink('linked'), 1200);
    return () => clearTimeout(done);
  }, [link]);

  const broken = (area: Area) => area.id === 'live' && link !== 'linked';
  const matches: Record<Filter, (area: Area) => boolean> = {
    all: () => true,
    active: (area) => isOn[area.id] && !broken(area),
    paused: (area) => !isOn[area.id] && !broken(area),
    reconnect: broken,
  };
  const words_ = plain(query).trim();
  const shown = areas.filter(
    (area) =>
      matches[filter](area) &&
      plain(
        `${area.name[lang]} ${area.sentence[lang]} ${area.chain.map(([key]) => services[key].name).join(' ')}`,
      ).includes(words_),
  );

  const list = (
    <>
      <div className="flex flex-wrap items-end gap-x-6 gap-y-5">
        <div className="min-w-0 flex-[1_1_280px]">
          <SearchField
            label={t.search}
            isLabelVisible
            clearLabel={t.clear}
            placeholder={t.placeholder}
            value={query}
            onChange={setQuery}
          />
        </div>
        <SegmentedControl
          label={t.state}
          isLabelVisible
          options={(['all', 'active', 'paused', 'reconnect'] as const).map((id) => ({
            id,
            label: t[id],
            count: areas.filter(matches[id]).length,
          }))}
          selected={[filter]}
          onChange={([next]) => setFilter((next ?? 'all') as Filter)}
        />
      </div>
      {shown.length > 0 ? (
        <AreaStack label={t.list}>
          {shown.map((area) => (
            <Card
              key={area.id}
              area={area}
              lang={lang}
              isOn={isOn[area.id]}
              onToggle={(on) => setOn((all) => ({ ...all, [area.id]: on }))}
              link={link}
              onReconnect={() => setLink('connecting')}
            />
          ))}
        </AreaStack>
      ) : (
        <EmptyState
          size="compact"
          illustration={null}
          title={t.noneTitle}
          body={t.noneBody}
          action={
            <Button
              variant="ink"
              size="sm"
              label={t.reset}
              onPress={() => {
                setQuery('');
                setFilter('all');
              }}
            />
          }
        />
      )}
    </>
  );

  return (
    <WebFrame current="areas" lang={lang} reviews={1} {...(onNavigate && { onNavigate })}>
      <PageHeader
        title={t.title}
        size="hero"
        actions={<Button size="sm" icon={Plus} label={t.create} href={webHref('builder')} />}
      />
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
        <section className="flex max-w-[720px] flex-col gap-[40px] pt-6">
          <PosterTitle level={2} size="page" tone="muted">
            {t.motto}
          </PosterTitle>
          <div className="max-w-[46ch]">
            <Text tone="muted">{t.emptyBody}</Text>
          </div>
          <div className="flex flex-wrap gap-3">
            <Button icon={Store} label={t.browse} href={webHref('store')} />
            <Button variant="line" label={t.link} href={webHref('services')} />
          </div>
        </section>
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
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/AreaList', excludeStories: ['AreaList'], ...webMeta };

export default meta;

export const Default: StoryObj<AreaListProps> = { render: (args) => <AreaList {...args} /> };
export const Empty: StoryObj = { render: () => <AreaList data="empty" /> };
export const Loading: StoryObj = { render: () => <AreaList data="loading" /> };
export const Failed: StoryObj = { render: () => <AreaList data="error" /> };
export const Offline: StoryObj = { render: () => <AreaList data="offline" /> };
export const English: StoryObj = { render: () => <AreaList lang="en" /> };
export const Phone: StoryObj = { render: () => <AreaList />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <AreaList />, ...atWidth('phone320') };
export const Tablet: StoryObj = { render: () => <AreaList />, ...atWidth('tablet820') };

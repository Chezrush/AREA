import type { Meta, StoryObj } from '@storybook/react-vite';
import {
  CircleAlert,
  CircleCheck,
  CircleDashed,
  Hand,
  Hourglass,
  LoaderCircle,
  Plus,
  RefreshCw,
  RotateCw,
  WifiOff,
} from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { EmptyState } from '../components/EmptyState';
import { FlowChain, type FlowStep } from '../components/FlowChain';
import { Notice } from '../components/Notice';
import { PageHeader } from '../components/PageHeader';
import { RunList, RunRow } from '../components/RunList';
import { SearchField } from '../components/SearchField';
import { SegmentedControl } from '../components/SegmentedControl';
import { Select } from '../components/Select';
import { Skeleton } from '../components/Skeleton';
import { Stale } from '../components/Stale';
import { StatusBadge } from '../components/StatusBadge';
import { atWidth, useWebLang, WebFrame, type WebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Historique',
    intro:
      'Chaque fois qu’un AREA tourne, tu retrouves ici ce qu’il a reçu, ce qu’il a fait et combien de temps ça a pris.',
    search: 'Rechercher',
    placeholder: 'AREA, service ou valeur',
    clear: 'Effacer',
    state: 'État',
    all: 'Toutes',
    succeeded: 'Réussies',
    failed: 'Échouées',
    todo: 'À traiter',
    period: 'Période',
    today: 'Aujourd’hui',
    week: '7 derniers jours',
    month: '30 derniers jours',
    yesterday: 'Hier',
    monday: 'Lundi 14 décembre',
    older: 'Vendredi 27 novembre',
    running: 'En cours',
    ok: 'Réussie',
    skipped: 'Rien à faire',
    retrying: 'Nouvel essai prévu',
    error: 'Échouée',
    review: 'En attente de revue',
    refused: 'Refusée en revue',
    emptyTitle: 'Rien n’a encore tourné',
    emptyBody:
      'Dès qu’un de tes AREA se déclenche, chaque exécution apparaît ici, étape par étape, avec ce qu’elle a reçu et produit.',
    create: 'Créer un AREA',
    noneTitle: 'Aucune exécution ne correspond',
    noneBody: 'Essaie un autre mot, une autre période ou tous les états.',
    reset: 'Effacer les filtres',
    loading: 'Chargement de l’historique',
    errorTitle: 'L’historique ne s’est pas chargé',
    errorBody: 'Le serveur n’a pas répondu. Tes AREA continuent de tourner.',
    offlineTitle: 'Connexion perdue',
    offlineBody:
      'Tu vois ce qui était affiché à 14:32. Rien ne peut être modifié tant que la connexion n’est pas revenue. On réessaie toutes les 10 secondes.',
    retry: 'Réessayer',
  },
  en: {
    title: 'History',
    intro:
      'Every time an AREA runs, you find here what it received, what it did and how long it took.',
    search: 'Search',
    placeholder: 'AREA, service or value',
    clear: 'Clear',
    state: 'State',
    all: 'All',
    succeeded: 'Succeeded',
    failed: 'Failed',
    todo: 'To handle',
    period: 'Period',
    today: 'Today',
    week: 'Last 7 days',
    month: 'Last 30 days',
    yesterday: 'Yesterday',
    monday: 'Monday 14 December',
    older: 'Friday 27 November',
    running: 'Running',
    ok: 'Succeeded',
    skipped: 'Nothing to do',
    retrying: 'Retry planned',
    error: 'Failed',
    review: 'Waiting for review',
    refused: 'Refused in review',
    emptyTitle: 'Nothing has run yet',
    emptyBody:
      'As soon as one of your AREAs is triggered, every run shows here, step by step, with what it received and produced.',
    create: 'Create an AREA',
    noneTitle: 'No run matches',
    noneBody: 'Try another word, another period or every state.',
    reset: 'Clear the filters',
    loading: 'Loading the history',
    errorTitle: 'The history did not load',
    errorBody: 'The server did not answer. Your AREAs keep running.',
    offlineTitle: 'Connection lost',
    offlineBody:
      'You see what was shown at 2:32 PM. Nothing can be changed until the connection is back. We try again every 10 seconds.',
    retry: 'Try again',
  },
};

const marks: Record<string, Omit<FlowStep, 'id'>> = {
  Gh: { mark: 'Gh', provider: 'github', name: 'GitHub' },
  Si: { mark: 'Si', name: 'Condition' },
  Di: { mark: 'Di', provider: 'discord', name: 'Discord' },
  Gm: { mark: 'Gm', provider: 'gmail', name: 'Gmail' },
  Gc: { mark: 'Gc', name: 'Google Calendar' },
  Td: { mark: 'Td', name: 'Microsoft To Do' },
  Sp: { mark: 'Sp', provider: 'spotify', name: 'Spotify' },
  Tw: { mark: 'Tw', provider: 'twitch', name: 'Twitch' },
};

const names = {
  release: { fr: 'Publication d’une release', en: 'Release announcement' },
  issues: { fr: 'Tri des issues', en: 'Issue triage' },
  artist: { fr: 'Mon artiste du moment', en: 'My artist right now' },
  live: { fr: 'Live Twitch', en: 'Twitch live alert' },
};

const looks = {
  running: { kind: 'live', icon: LoaderCircle },
  ok: { kind: 'ok', icon: CircleCheck },
  skipped: { kind: 'neutral', icon: CircleDashed },
  retrying: { kind: 'warn', icon: RotateCw },
  error: { kind: 'bad', icon: CircleAlert },
  review: { kind: 'warn', icon: Hourglass },
  refused: { kind: 'neutral', icon: Hand },
} as const;

type Day = 'today' | 'yesterday' | 'monday' | 'older';

interface Run {
  day: Day;
  time: string;
  area: keyof typeof names;
  value: Record<WebLang, string>;
  chain: string;
  /** Index of the last step reached. */
  reached: number;
  state: keyof typeof looks;
  detail: Record<WebLang, string>;
  /** Waits for something the reader can do. */
  isTodo?: boolean;
}

const same = (text: string) => ({ fr: text, en: text });
const release = 'Gh Si Di Gm Gc Td';
const triage = 'Gh Si Di Gh';

const runs: readonly Run[] = [
  {
    day: 'today',
    time: '14:32',
    area: 'release',
    value: same('Release v2.4.0'),
    chain: release,
    reached: 3,
    state: 'running',
    detail: { fr: 'Étape 4 sur 6', en: 'Step 4 of 6' },
  },
  {
    day: 'today',
    time: '14:20',
    area: 'issues',
    value: {
      fr: 'Issue #212 « Crash au démarrage »',
      en: 'Issue #212 “Crash at start”',
    },
    chain: triage,
    reached: 3,
    state: 'ok',
    detail: { fr: '2,1 s', en: '2.1 s' },
  },
  {
    day: 'today',
    time: '13:05',
    area: 'release',
    value: {
      fr: 'Release v2.4.0-rc.2 : une préversion',
      en: 'Release v2.4.0-rc.2: a pre-release',
    },
    chain: release,
    reached: 1,
    state: 'skipped',
    detail: { fr: '0,4 s', en: '0.4 s' },
  },
  {
    day: 'today',
    time: '11:48',
    area: 'issues',
    value: { fr: 'Issue #211 « Doc à jour »', en: 'Issue #211 “Docs up to date”' },
    chain: triage,
    reached: 2,
    state: 'retrying',
    detail: {
      fr: 'Discord ne répondait pas. Nouvel essai à 14:50',
      en: 'Discord did not answer. Next try at 2:50 PM',
    },
  },
  {
    day: 'today',
    time: '09:10',
    area: 'release',
    value: same('Release v2.3.9'),
    chain: release,
    reached: 2,
    state: 'error',
    detail: { fr: 'Gmail a refusé l’envoi', en: 'Gmail refused to send' },
  },
  {
    day: 'yesterday',
    time: '18:04',
    area: 'artist',
    value: same('« Ta reine », Angèle'),
    chain: 'Sp Di',
    reached: 1,
    state: 'ok',
    detail: { fr: '0,9 s', en: '0.9 s' },
  },
  {
    day: 'yesterday',
    time: '16:40',
    area: 'release',
    value: same('Release v2.3.8'),
    chain: release,
    reached: 3,
    state: 'review',
    detail: { fr: 'Le mail attend ton accord', en: 'The mail waits for your approval' },
    isTodo: true,
  },
  {
    day: 'monday',
    time: '20:15',
    area: 'live',
    value: { fr: 'Live de lea_live', en: 'Live of lea_live' },
    chain: 'Tw Di',
    reached: 0,
    state: 'error',
    detail: {
      fr: 'Twitch demande une nouvelle autorisation',
      en: 'Twitch asks for a new authorisation',
    },
    isTodo: true,
  },
  {
    day: 'monday',
    time: '19:02',
    area: 'live',
    value: { fr: 'Live de lea_live', en: 'Live of lea_live' },
    chain: 'Tw Di',
    reached: 0,
    state: 'refused',
    detail: { fr: 'Tu as refusé le message', en: 'You refused the message' },
  },
  {
    day: 'older',
    time: '10:30',
    area: 'issues',
    value: { fr: 'Issue #180 « Traduction »', en: 'Issue #180 “Translation”' },
    chain: triage,
    reached: 3,
    state: 'ok',
    detail: { fr: '1,8 s', en: '1.8 s' },
  },
];

const days: readonly Day[] = ['today', 'yesterday', 'monday', 'older'];
const periods = { today: ['today'], week: ['today', 'yesterday', 'monday'], month: days };
type Period = keyof typeof periods;
type Filter = 'all' | 'succeeded' | 'failed' | 'todo';

const filters: Record<Filter, (run: Run) => boolean> = {
  all: () => true,
  succeeded: (run) => run.state === 'ok',
  failed: (run) => run.state === 'error',
  todo: (run) => run.isTodo === true,
};

const plain = (text: string) =>
  text
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

export interface HistoryProps {
  data?: 'list' | 'empty' | 'loading' | 'error' | 'offline';
  lang?: WebLang;
  onNavigate?: (href: string) => void;
}

export function History({ data = 'list', lang: forced, onNavigate }: HistoryProps) {
  const [lang] = useWebLang(forced);
  const t = words[lang];
  const [state, setState] = useState(data);
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<Filter>('all');
  const [period, setPeriod] = useState<Period>('week');

  const chainOf = (run: Run) =>
    run.chain.split(' ').map((key, i) => ({ ...(marks[key] as FlowStep), id: `${key}-${i}` }));
  const inPeriod = runs.filter((run) => periods[period].includes(run.day));
  const wanted = plain(query).trim();
  const shown = inPeriod.filter(
    (run) =>
      filters[filter](run) &&
      plain(
        `${names[run.area][lang]} ${run.value[lang]} ${chainOf(run)
          .map((step) => step.name)
          .join(' ')}`,
      ).includes(wanted),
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
          options={(['all', 'succeeded', 'failed', 'todo'] as const).map((id) => ({
            id,
            label: t[id],
            count: inPeriod.filter(filters[id]).length,
          }))}
          selected={[filter]}
          onChange={([next]) => setFilter((next ?? 'all') as Filter)}
        />
        <Select
          label={t.period}
          placeholder={t.week}
          value={period}
          onChange={(value) => setPeriod(value as Period)}
          options={(['today', 'week', 'month'] as const).map((id) => ({ id, label: t[id] }))}
        />
      </div>
      {days.map((day) => {
        const ofDay = shown.filter((run) => run.day === day);
        if (ofDay.length === 0) return null;
        return (
          <RunList key={day} title={t[day]}>
            {ofDay.map((run) => {
              const steps = chainOf(run);
              return (
                <RunRow
                  key={`${day}-${run.time}`}
                  time={run.time}
                  title={names[run.area][lang]}
                  subtitle={run.value[lang]}
                  href={run.state === 'error' ? `${webHref('run')}/failed` : webHref('run')}
                  chain={
                    <FlowChain
                      size="sm"
                      steps={steps}
                      reached={run.reached}
                      {...(run.state === 'running' && { activeIndex: run.reached })}
                      summary={steps.map((step) => step.name).join(', ')}
                    />
                  }
                  status={<StatusBadge {...looks[run.state]} label={t[run.state]} />}
                  detail={run.detail[lang]}
                />
              );
            })}
          </RunList>
        );
      })}
      {shown.length === 0 && (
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
                setPeriod('week');
              }}
            />
          }
        />
      )}
    </>
  );

  return (
    <WebFrame current="history" lang={lang} {...(onNavigate && { onNavigate })}>
      <PageHeader title={t.title} intro={t.intro} />
      {state === 'loading' && (
        <div aria-busy="true" className="flex flex-col gap-4">
          <p role="status" className="sr-only">
            {t.loading}
          </p>
          <Skeleton rows={5} height="item" />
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
          action={<Button size="sm" icon={Plus} label={t.create} href={webHref('builder')} />}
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
    </WebFrame>
  );
}

// The component is exported for the tests: it is not a story.
const meta: Meta = { title: 'Web/Screens/History', excludeStories: ['History'], ...webMeta };

export default meta;

export const Default: StoryObj<HistoryProps> = { render: (args) => <History {...args} /> };
export const Empty: StoryObj = { render: () => <History data="empty" /> };
export const Loading: StoryObj = { render: () => <History data="loading" /> };
export const Failed: StoryObj = { render: () => <History data="error" /> };
export const Offline: StoryObj = { render: () => <History data="offline" /> };
export const English: StoryObj = { render: () => <History lang="en" /> };
export const Phone: StoryObj = { render: () => <History />, ...atWidth('phone390') };
export const Narrow: StoryObj = { render: () => <History />, ...atWidth('phone320') };
export const Tablet: StoryObj = { render: () => <History />, ...atWidth('tablet820') };

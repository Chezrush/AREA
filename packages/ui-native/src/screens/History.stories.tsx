import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  Ban,
  CircleAlert,
  CircleCheck,
  CircleSlash,
  Hourglass,
  LoaderCircle,
  RotateCw,
} from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { EmptyState } from '../components/EmptyState';
import { RunList, RunRow } from '../components/RunList';
import { ScreenTitle } from '../components/ScreenTitle';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { areas, Mark, type ServiceId } from './area-sample';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
  useLang,
} from './frame';

const badges = {
  running: { kind: 'live', icon: LoaderCircle },
  done: { kind: 'ok', icon: CircleCheck },
  skipped: { kind: 'neutral', icon: CircleSlash },
  retry: { kind: 'neutral', icon: RotateCw },
  review: { kind: 'warn', icon: Hourglass },
  failed: { kind: 'bad', icon: CircleAlert },
  refused: { kind: 'neutral', icon: Ban },
} as const;

const copy = {
  fr: {
    title: 'Historique',
    filter: 'Filtrer',
    all: 'Tout',
    failures: 'Échecs',
    reviews: 'Revues',
    today: 'Aujourd’hui',
    yesterday: 'Hier',
    monday: 'Lundi 14 décembre',
    running: 'En cours',
    done: 'Réussie',
    skipped: 'Rien à faire',
    retry: 'Nouvel essai prévu',
    review: 'En attente de revue',
    failed: 'Échouée',
    refused: 'Refusée',
    issue: 'Issue #212 « Crash au démarrage »',
    pre: 'Une préversion : rien à envoyer',
    later: 'Discord ne répondait pas. Nouvel essai à 14:50',
    track: '« Ta reine », Angèle',
    mail: 'Le mail attend ton accord',
    auth: 'Twitch demande une nouvelle autorisation',
    declined: 'Tu as refusé le message',
    noneTitle: 'Rien à montrer',
    noneBody: 'Aucune exécution ne correspond à ce filtre.',
  },
  en: {
    title: 'History',
    filter: 'Filter',
    all: 'All',
    failures: 'Failures',
    reviews: 'Reviews',
    today: 'Today',
    yesterday: 'Yesterday',
    monday: 'Monday 14 December',
    running: 'Running',
    done: 'Passed',
    skipped: 'Nothing to do',
    retry: 'Retry planned',
    review: 'Waiting for review',
    failed: 'Failed',
    refused: 'Refused',
    issue: 'Issue #212 “Crash on startup”',
    pre: 'A pre-release: nothing to send',
    later: 'Discord did not answer. Next try at 14:50',
    track: '“Ta reine”, Angèle',
    mail: 'The email waits for your approval',
    auth: 'Twitch asks for a new authorisation',
    declined: 'You refused the message',
    noneTitle: 'Nothing to show',
    noneBody: 'No run matches this filter.',
  },
} as const;

type Day = 'today' | 'yesterday' | 'monday';

const runs: readonly {
  day: Day;
  time: string;
  area: 'release' | 'issues' | 'twitch' | 'artist';
  text: 'issue' | 'pre' | 'later' | 'track' | 'mail' | 'auth' | 'declined' | null;
  state: keyof typeof badges;
  service: ServiceId;
  opens: readonly [screen: string, state?: string];
}[] = [
  {
    day: 'today',
    time: '14:32',
    area: 'release',
    text: null,
    state: 'running',
    service: 'gm',
    opens: ['live'],
  },
  {
    day: 'today',
    time: '14:20',
    area: 'issues',
    text: 'issue',
    state: 'done',
    service: 'gh',
    opens: ['run'],
  },
  {
    day: 'today',
    time: '13:05',
    area: 'release',
    text: 'pre',
    state: 'skipped',
    service: 'gh',
    opens: ['run'],
  },
  {
    day: 'today',
    time: '11:48',
    area: 'issues',
    text: 'later',
    state: 'retry',
    service: 'di',
    opens: ['run'],
  },
  {
    day: 'yesterday',
    time: '18:04',
    area: 'artist',
    text: 'track',
    state: 'done',
    service: 'sp',
    opens: ['run'],
  },
  {
    day: 'yesterday',
    time: '16:40',
    area: 'release',
    text: 'mail',
    state: 'review',
    service: 'gm',
    opens: ['reviews'],
  },
  {
    day: 'monday',
    time: '20:15',
    area: 'twitch',
    text: 'auth',
    state: 'failed',
    service: 'tw',
    opens: ['run', 'failed'],
  },
  {
    day: 'monday',
    time: '19:02',
    area: 'twitch',
    text: 'declined',
    state: 'refused',
    service: 'di',
    opens: ['reviews'],
  },
];

interface Props {
  platform: PhonePlatform;
  lang?: Lang;
}

function HistoryContent() {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const [filter, setFilter] = useState('all');
  const shown = runs.filter(
    (run) =>
      filter === 'all' ||
      (filter === 'failures' && run.state === 'failed') ||
      (filter === 'reviews' && (run.state === 'review' || run.state === 'refused')),
  );
  const days: Day[] = ['today', 'yesterday', 'monday'];
  return (
    <PhoneScroll style={{ gap: 18 }}>
      {/* The room of a large title that has not collapsed yet. */}
      <View style={{ paddingTop: 66 }}>
        <ScreenTitle size="sm">{t.title}</ScreenTitle>
      </View>
      <Tabs
        label={t.filter}
        selected={filter}
        onChange={setFilter}
        items={[
          { id: 'all', label: t.all },
          { id: 'failures', label: t.failures },
          { id: 'reviews', label: t.reviews },
        ]}
      />
      {shown.length === 0 && <EmptyState title={t.noneTitle} body={t.noneBody} />}
      {days.map((day) => {
        const ofDay = shown.filter((run) => run.day === day);
        if (ofDay.length === 0) return null;
        return (
          <RunList key={day} title={t[day]}>
            {ofDay.map((run) => (
              <RunRow
                key={run.time}
                time={run.time}
                title={areas[lang][run.area].name}
                subtitle={run.text === null ? 'Release v2.4.0' : t[run.text]}
                status={<StatusBadge {...badges[run.state]} label={t[run.state]} />}
                mark={<Mark id={run.service} />}
                onPress={() => go(...run.opens)}
              />
            ))}
          </RunList>
        );
      })}
    </PhoneScroll>
  );
}

function HistoryScreen({ platform, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="history" {...(lang && { lang })}>
      <HistoryContent />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/History',
  component: HistoryScreen,
  parameters: screenParameters,
} satisfies Meta<typeof HistoryScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

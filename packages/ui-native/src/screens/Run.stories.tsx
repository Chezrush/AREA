import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleAlert, CircleCheck, CircleDashed, Monitor, Plug, Split } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Icon } from '../components/Icon';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { RunTimeline, type TimelinePanel, type TimelineStep } from '../components/RunTimeline';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { Mark } from './area-sample';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
  useLater,
} from './frame';

const copy = {
  fr: {
    back: 'Retour à l’historique',
    steps: 'Les étapes',
    values: 'Reçu et produit',
    received: 'Reçu',
    produced: 'Produit',
    done: 'Réussie',
    failed: 'Échouée',
    notRun: 'Pas lancée',
    truth: 'Vraie',
    once: '1 essai',
    issues: 'Tri des issues',
    okBadge: 'Réussie, 4 étapes sur 4',
    okWhen: 'Aujourd’hui à 14:20 · 2,1 s',
    opened: 'Une issue est ouverte',
    contains: 'Le titre contient « crash »',
    condition: 'Condition',
    bugs: 'Message dans #bugs',
    server: 'Discord · serveur Studio',
    label: 'Ajouter l’étiquette « bug »',
    issue: 'Issue',
    title: 'Titre',
    crash: 'Crash au démarrage',
    author: 'Auteur',
    link: 'Lien',
    field: 'Champ comparé',
    result: 'Résultat',
    yes: 'Oui',
    channel: 'Salon',
    message: 'Message',
    live: 'Live Twitch',
    failedBadge: 'Échouée à l’étape 2 sur 3',
    failedWhen: 'Lundi 14 décembre à 20:15',
    noticeTitle: 'Le message dans #lives n’est pas parti',
    noticeBody: 'Reconnecte Twitch et les prochains lives seront annoncés normalement.',
    reconnect: 'Reconnecter Twitch',
    connecting: 'Connexion à Twitch',
    fixed: 'Twitch est reconnecté',
    fixedBody: 'Les prochains lives seront annoncés normalement.',
    starts: 'Un live commence',
    read: 'Lire le titre et la catégorie',
    lives: 'Message dans #lives',
    total: '1 min 30 au total',
    thrice: '3 essais',
    error:
      'Twitch ne reconnaît plus l’accès d’AREA à ton compte. Ça arrive quand l’autorisation expire, ou après un changement de mot de passe.',
    technical: 'Détail technique',
    answer: 'Réponse de Twitch',
    code: 'Code',
    reason: 'Motif',
    skipped: 'L’étape d’avant a échoué : celle-ci n’a pas tourné.',
    rerunStart: 'Pour relancer cette exécution, ouvre-la sur ',
    web: 'le web',
  },
  en: {
    back: 'Back to the history',
    steps: 'The steps',
    values: 'Received and produced',
    received: 'Received',
    produced: 'Produced',
    done: 'Passed',
    failed: 'Failed',
    notRun: 'Not run',
    truth: 'True',
    once: '1 attempt',
    issues: 'Issue triage',
    okBadge: 'Passed, 4 steps out of 4',
    okWhen: 'Today at 14:20 · 2.1 s',
    opened: 'An issue is opened',
    contains: 'The title contains “crash”',
    condition: 'Condition',
    bugs: 'Message in #bugs',
    server: 'Discord · Studio server',
    label: 'Add the “bug” label',
    issue: 'Issue',
    title: 'Title',
    crash: 'Crash on startup',
    author: 'Author',
    link: 'Link',
    field: 'Compared field',
    result: 'Result',
    yes: 'Yes',
    channel: 'Channel',
    message: 'Message',
    live: 'Twitch live',
    failedBadge: 'Failed at step 2 of 3',
    failedWhen: 'Monday 14 December at 20:15',
    noticeTitle: 'The message in #lives was not sent',
    noticeBody: 'Reconnect Twitch and the next streams are announced as usual.',
    reconnect: 'Reconnect Twitch',
    connecting: 'Connecting to Twitch',
    fixed: 'Twitch is connected again',
    fixedBody: 'The next streams are announced as usual.',
    starts: 'A stream starts',
    read: 'Read the title and the category',
    lives: 'Message in #lives',
    total: '1 min 30 in total',
    thrice: '3 attempts',
    error:
      'Twitch no longer recognises the access of AREA to your account. This happens when the authorisation expires, or after a password change.',
    technical: 'Technical detail',
    answer: 'Answer of Twitch',
    code: 'Code',
    reason: 'Reason',
    skipped: 'The step before failed: this one did not run.',
    rerunStart: 'To run it again, open it on ',
    web: 'the web',
  },
} as const;

interface Props {
  platform: PhonePlatform;
  state?: 'passed' | 'failed';
  lang?: Lang;
}

function RunContent({ state = 'passed' }: Pick<Props, 'state'>) {
  const t = useCopy(copy);
  const go = useGo();
  const [connection, setConnection] = useState<'broken' | 'connecting' | 'fixed'>('broken');
  const isFailed = state === 'failed';
  const done = { state: 'succeeded', stateLabel: t.done, attempts: t.once } as const;
  const values = (received: TimelinePanel['rows'], produced: TimelinePanel['rows']) => ({
    panelsLabel: t.values,
    panels: [
      { title: t.received, rows: received },
      { title: t.produced, rows: produced },
    ],
  });
  const passed: TimelineStep[] = [
    {
      id: 'issue',
      title: t.opened,
      subtitle: 'GitHub · lea-martin/area',
      mark: <Mark id="gh" size="md" />,
      ...done,
      time: '0,3 s',
      isPanelsOpen: true,
      ...values(
        [
          { label: t.issue, value: '#212' },
          { label: t.title, value: t.crash },
          { label: t.author, value: 'hugo-b' },
        ],
        [{ label: t.link, value: 'github.example/lea-martin/area/issues/212' }],
      ),
    },
    {
      id: 'condition',
      title: t.contains,
      subtitle: t.condition,
      mark: <ServiceDrop mark="" icon={Split} color="litchi" />,
      ...done,
      stateLabel: t.truth,
      time: '0,01 s',
      ...values([{ label: t.field, value: t.crash }], [{ label: t.result, value: t.yes }]),
    },
    {
      id: 'message',
      title: t.bugs,
      subtitle: t.server,
      mark: <Mark id="di" size="md" />,
      ...done,
      time: '0,9 s',
      ...values([{ label: t.channel, value: '#bugs' }], [{ label: t.message, value: t.crash }]),
    },
    {
      id: 'label',
      title: t.label,
      subtitle: 'GitHub · lea-martin/area',
      mark: <Mark id="gh" size="md" />,
      ...done,
      time: '0,9 s',
      ...values([{ label: t.issue, value: '#212' }], [{ label: t.result, value: 'bug' }]),
    },
  ];
  const failed: TimelineStep[] = [
    {
      id: 'live',
      title: t.starts,
      subtitle: 'Twitch · lea_live',
      mark: <Mark id="tw" size="md" />,
      ...done,
      time: '0,2 s',
      ...values([{ label: t.channel, value: 'lea_live' }], [{ label: t.title, value: 'Speedrun' }]),
    },
    {
      id: 'read',
      title: t.read,
      subtitle: 'Twitch · lea_live',
      mark: <Mark id="tw" size="md" />,
      state: 'failed',
      stateLabel: t.failed,
      time: t.total,
      attempts: t.thrice,
      ...values([{ label: t.channel, value: 'lea_live' }], [{ label: t.result, value: '—' }]),
      detail: <Text variant="strong">{t.error}</Text>,
      more: {
        label: t.technical,
        panels: [
          {
            title: t.answer,
            rows: [
              { label: t.code, value: '401' },
              { label: t.reason, value: 'invalid_token' },
            ],
          },
        ],
      },
    },
    {
      id: 'lives',
      title: t.lives,
      subtitle: t.server,
      mark: <Mark id="di" size="md" />,
      state: 'queued',
      stateIcon: CircleDashed,
      stateLabel: t.notRun,
      isAhead: true,
      detail: (
        <Text variant="label" tone="muted">
          {t.skipped}
        </Text>
      ),
    },
  ];
  const later = useLater();
  const reconnect = () => {
    setConnection('connecting');
    later(() => setConnection('fixed'), 1500);
  };
  return (
    <PhoneScroll style={{ gap: 14 }}>
      <AppBar onBack={() => go('history')} backLabel={t.back} />
      <ScreenTitle size="xs">{isFailed ? t.live : t.issues}</ScreenTitle>
      {isFailed ? (
        <StatusBadge kind="bad" icon={CircleAlert} label={t.failedBadge} />
      ) : (
        <StatusBadge kind="live" icon={CircleCheck} label={t.okBadge} />
      )}
      <Text>{isFailed ? t.failedWhen : t.okWhen}</Text>
      {isFailed &&
        (connection === 'fixed' ? (
          <Notice title={t.fixed} body={t.fixedBody} icon={CircleCheck} />
        ) : (
          <Notice
            kind="danger"
            title={t.noticeTitle}
            body={t.noticeBody}
            action={
              <Button
                label={t.reconnect}
                icon={Plug}
                variant="cassis"
                size="sm"
                isPending={connection === 'connecting'}
                pendingLabel={t.connecting}
                onPress={reconnect}
              />
            }
          />
        ))}
      <RunTimeline key={state} label={t.steps} steps={isFailed ? failed : passed} />
      {isFailed && (
        <View style={{ flexDirection: 'row', gap: 12, paddingHorizontal: 4 }}>
          <Icon icon={Monitor} size="sm" />
          <View style={{ flex: 1 }}>
            <Text variant="label" tone="muted">
              {t.rerunStart}
              <Link href="https://area.example.com" isInline>
                {t.web}
              </Link>
              .
            </Text>
          </View>
        </View>
      )}
    </PhoneScroll>
  );
}

function RunScreen({ platform, state, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="history" {...(lang && { lang })}>
      <RunContent {...(state && { state })} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Run',
  component: RunScreen,
  parameters: screenParameters,
} satisfies Meta<typeof RunScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const FailedIos: Story = { args: { platform: 'ios', state: 'failed' } };
export const FailedAndroid: Story = { args: { platform: 'android', state: 'failed' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };
export const EnglishFailedIos: Story = { args: { platform: 'ios', state: 'failed', lang: 'en' } };

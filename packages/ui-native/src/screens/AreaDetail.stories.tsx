import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  ArrowRight,
  CircleCheck,
  CirclePause,
  CircleSlash,
  ExternalLink,
  Hourglass,
  LoaderCircle,
  Radio,
} from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { FlowChain } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { HeroPanel } from '../components/HeroPanel';
import { Link } from '../components/Link';
import { RunList, RunRow } from '../components/RunList';
import { ScreenTitle } from '../components/ScreenTitle';
import { StatusBadge } from '../components/StatusBadge';
import { StepList } from '../components/StepList';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
import { areas, chain, Mark, tones, useSession } from './area-sample';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  phones,
  screenParameters,
  useCopy,
  useGo,
  useLang,
  usePlatform,
} from './frame';

const copy = {
  fr: {
    back: 'Retour à Mes AREA',
    enable: (name: string) => `Activer ${name}`,
    running: 'En cours',
    active: 'Actif',
    paused: 'En pause',
    follow: 'Suivre en direct',
    at: 'étape 4 sur 6',
    edit: 'Modifier sur le web',
    editNote: 'Le builder s’ouvre dans ton navigateur, sur cet AREA.',
    opening: 'Ouverture du builder dans le navigateur.',
    chain: 'La chaîne',
    steps: 'Étapes, en lecture seule',
    runs: 'Dernières exécutions',
    all: 'Tout l’historique',
    yesterday: 'Hier',
    tuesday: 'Mar.',
    monday: 'Lun.',
    review: 'En attente de revue',
    done: 'Réussie',
    skipped: 'Rien à faire',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    back: 'Back to My AREAs',
    enable: (name: string) => `Turn on ${name}`,
    running: 'Running',
    active: 'Active',
    paused: 'Paused',
    follow: 'Follow live',
    at: 'step 4 of 6',
    edit: 'Edit on the web',
    editNote: 'The builder opens in your browser, on this AREA.',
    opening: 'Opening the builder in the browser.',
    chain: 'The chain',
    steps: 'Steps, read only',
    runs: 'Last runs',
    all: 'Whole history',
    yesterday: 'Yest.',
    tuesday: 'Tue',
    monday: 'Mon',
    review: 'Waiting for review',
    done: 'Passed',
    skipped: 'Nothing to do',
    toasts: 'Messages',
    close: 'Close',
  },
} as const;

interface Props {
  platform: PhonePlatform;
  lang?: Lang;
}

function DetailContent() {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const platform = usePlatform();
  const { opened, paused, setActive } = useSession();
  const [toasts] = useState(createToasts);
  const area = areas[lang][opened];
  const isPaused = paused[opened];
  const isRunning = opened === 'release' && !isPaused;
  const badge = isPaused
    ? ({ icon: CirclePause, label: t.paused } as const)
    : isRunning
      ? ({ icon: LoaderCircle, label: t.running } as const)
      : ({ icon: CircleCheck, label: t.active } as const);
  const runs = [
    {
      time: '14:32',
      title: 'Release v2.4.0',
      status: <StatusBadge kind="live" icon={LoaderCircle} label={t.running} />,
      onPress: () => go('live'),
    },
    {
      time: t.yesterday,
      title: 'Release v2.3.8',
      status: <StatusBadge kind="warn" icon={Hourglass} label={t.review} />,
      onPress: () => go('history'),
    },
    {
      time: t.tuesday,
      title: 'Release v2.3.7',
      status: <StatusBadge kind="ok" icon={CircleCheck} label={t.done} />,
      onPress: () => go('run'),
    },
    {
      time: t.monday,
      title: 'Release v2.3.6-rc.1',
      status: <StatusBadge kind="neutral" icon={CircleSlash} label={t.skipped} />,
      onPress: () => go('history'),
    },
  ];
  return (
    <>
      <HeroPanel
        color={tones[opened]}
        topInset={phones[platform].top}
        bottomInset={platform === 'ios' ? 128 : 132}
        header={
          <>
            <AppBar
              onBack={() => go('home')}
              backLabel={t.back}
              center={<StatusBadge kind="ink" {...badge} />}
              trailing={
                <Switch
                  label={t.enable(area.name)}
                  isSelected={!isPaused}
                  onChange={(isActive) => setActive(opened, isActive)}
                />
              }
            />
            <ScreenTitle size="xs">{area.name}</ScreenTitle>
            <Text variant="strong">{area.description}</Text>
            <FlowChain
              steps={chain(
                area.steps.map((step) => step.id),
                lang,
              )}
              summary={area.summary}
              {...(isRunning && { activeIndex: 3 })}
              isOff={isPaused}
            />
          </>
        }
      >
        {isRunning && (
          <Button
            label={t.follow}
            detail={t.at}
            icon={Radio}
            isFullWidth
            onPress={() => go('live')}
          />
        )}
        <Button
          label={t.edit}
          icon={ExternalLink}
          variant="line"
          isFullWidth
          onPress={() => toasts.show({ message: t.opening })}
        />
        <Text variant="label" tone="muted" isCentered>
          {t.editNote}
        </Text>
        <View style={{ marginTop: 14 }}>
          <Heading level={2}>{t.chain}</Heading>
        </View>
        <StepList
          label={t.steps}
          steps={area.steps.map((step, index) => ({
            id: `${step.id}-${index}`,
            title: step.title,
            subtitle: step.subtitle,
            mark: <Mark id={step.id} />,
            ...(step.note !== undefined && { note: step.note }),
          }))}
        />
        {opened === 'release' && (
          <>
            <View style={{ marginTop: 14 }}>
              <Heading level={2}>{t.runs}</Heading>
            </View>
            <RunList label={t.runs}>
              {runs.map((run) => (
                <RunRow key={run.title} {...run} />
              ))}
            </RunList>
          </>
        )}
        <Link href="#history" icon={ArrowRight} onPress={() => go('history')}>
          {t.all}
        </Link>
      </HeroPanel>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function AreaDetailScreen({ platform, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="home" barColor="#25060F" {...(lang && { lang })}>
      <DetailContent />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/AreaDetail',
  component: AreaDetailScreen,
  parameters: screenParameters,
} satisfies Meta<typeof AreaDetailScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

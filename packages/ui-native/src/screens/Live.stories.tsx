import { palette } from '@area/ui-tokens';
import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, ListOrdered, LoaderCircle, RotateCw } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { ScrollView, View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Celebration } from '../components/Celebration';
import { LiveRun } from '../components/LiveRun';
import { StatusBadge } from '../components/StatusBadge';
import { StepList } from '../components/StepList';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  phones,
  screenParameters,
  useCopy,
  useGo,
} from './frame';

const copy = {
  fr: {
    back: 'Retour à l’AREA',
    title: 'Publication d’une release',
    meta: 'Release v2.4.0 · lancée à 14:32',
    at: (step: number) => `Étape ${step} sur 6`,
    steps: 'Étapes',
    ok: 'Réussie',
    yes: 'Oui',
    running: 'En cours',
    queued: 'En file',
    titles: [
      'Une release est publiée',
      'Ce n’est pas une préversion',
      'Message dans #annonces',
      'Mail aux testeurs',
      'Événement « Déploiement »',
      'Tâche « Vérifier la prod »',
    ],
    condition: 'Condition',
    done: 'Fait.',
    passed: 'Les 6 étapes sont passées, en 3,3 secondes.',
    detail: 'Voir le détail',
    replay: 'Revoir l’exécution',
  },
  en: {
    back: 'Back to the AREA',
    title: 'Publishing a release',
    meta: 'Release v2.4.0 · started at 14:32',
    at: (step: number) => `Step ${step} of 6`,
    steps: 'Steps',
    ok: 'Succeeded',
    yes: 'Yes',
    running: 'Running',
    queued: 'Queued',
    titles: [
      'A release is published',
      'It is not a pre-release',
      'Message in #announcements',
      'Mail to the testers',
      'Event “Deployment”',
      'Task “Check production”',
    ],
    condition: 'Condition',
    done: 'Done.',
    passed: 'All 6 steps passed, in 3.3 seconds.',
    detail: 'See the detail',
    replay: 'Watch the run again',
  },
};

const chain = [
  { id: 'gh', mark: 'Gh', provider: 'github', service: 'GitHub' },
  { id: 'if', mark: 'Si' },
  { id: 'di', mark: 'Di', provider: 'discord', service: 'Discord' },
  { id: 'gm', mark: 'Gm', provider: 'gmail', service: 'Gmail' },
  { id: 'gc', mark: 'Gc', provider: 'google', service: 'Google Calendar' },
  { id: 'td', mark: 'Td', provider: 'microsoft', service: 'Microsoft To Do' },
] as const;

/** A run followed step by step, up to its celebration. */
export function LiveScreen({
  platform,
  lang,
  start = 3,
  isStill = false,
}: {
  platform: PhonePlatform;
  lang?: Lang;
  /** Index of the running step; 6 once the run is over. */
  start?: number;
  isStill?: boolean;
}) {
  return (
    <PhoneFrame platform={platform} barColor={palette.cassis} {...(lang && { lang })}>
      <Run platform={platform} start={start} isStill={isStill} />
    </PhoneFrame>
  );
}

function Run({
  platform,
  start,
  isStill,
}: {
  platform: PhonePlatform;
  start: number;
  isStill: boolean;
}) {
  const words = useCopy(copy);
  const go = useGo();
  const [at, setAt] = useState(start);
  const isDone = at >= chain.length;
  useEffect(() => {
    if (isStill || isDone) return;
    const timer = setTimeout(() => setAt(at + 1), 1900);
    return () => clearTimeout(timer);
  }, [at, isDone, isStill]);
  const top = phones[platform].top;
  const back = <AppBar onBack={() => go('home')} backLabel={words.back} color={palette.cassis} />;
  if (isDone) {
    return (
      <Celebration
        title={words.done}
        description={words.passed}
        topInset={top}
        bottomInset={40}
        close={<View style={{ width: 48 }}>{back}</View>}
        status={<StatusBadge kind="ink" icon={CircleCheck} label={words.ok} />}
        actions={
          <>
            <Button label={words.detail} variant="ink" isFullWidth onPress={() => go('history')} />
            <Button
              label={words.replay}
              icon={RotateCw}
              variant="line"
              isFullWidth
              onPress={() => setAt(2)}
            />
          </>
        }
      />
    );
  }
  return (
    <ScrollView style={{ flex: 1 }} contentContainerStyle={{ flexGrow: 1 }}>
      <LiveRun
        title={words.title}
        meta={words.meta}
        topInset={top}
        header={
          <AppBar
            onBack={() => go('home')}
            backLabel={words.back}
            color={palette.cassis}
            center={<StatusBadge kind="ink" icon={LoaderCircle} label={words.at(at + 1)} />}
          />
        }
        chain={{
          steps: chain,
          summary: `${words.at(at + 1)}, ${words.titles[at]}`,
          activeIndex: at,
        }}
      >
        <StepList
          label={words.steps}
          steps={chain.map((step, index) => ({
            id: step.id,
            title: words.titles[index] ?? '',
            subtitle: 'service' in step ? step.service : words.condition,
            isAhead: index > at,
            status:
              index < at ? (
                <StatusBadge
                  kind="ok"
                  icon={CircleCheck}
                  label={index === 1 ? words.yes : words.ok}
                />
              ) : index === at ? (
                <StatusBadge kind="live" icon={LoaderCircle} label={words.running} />
              ) : (
                <StatusBadge kind="neutral" icon={ListOrdered} label={words.queued} />
              ),
          }))}
        />
      </LiveRun>
    </ScrollView>
  );
}

const meta = {
  title: 'Mobile/Screens/Live',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <LiveScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <LiveScreen platform="android" /> };
export const StepFourIos: StoryObj = { render: () => <LiveScreen platform="ios" isStill /> };
export const StepFourAndroid: StoryObj = {
  render: () => <LiveScreen platform="android" isStill />,
};
export const DoneIos: StoryObj = { render: () => <LiveScreen platform="ios" start={6} /> };
export const DoneAndroid: StoryObj = { render: () => <LiveScreen platform="android" start={6} /> };
export const EnglishIos: StoryObj = { render: () => <LiveScreen platform="ios" lang="en" /> };

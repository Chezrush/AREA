import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { useEffect, useState } from 'react';
import { AccessibilityInfo, View } from 'react-native';
import { Button } from '../components/Button';
import { RunTimeline } from '../components/RunTimeline';
import { type RunState, runStatus } from '../components/run-status';
import { ScreenTitle } from '../components/ScreenTitle';
import { Text } from '../components/Text';
import { AnimPhone, type AnimScreenProps, type Rules } from './anim-parts';
import { Mark, type ServiceId } from './area-sample';
import { screenParameters, useCopy, useGo } from './frame';

const rules: Record<'fr' | 'en', Rules> = {
  fr: {
    title: 'Une exécution qui avance',
    lead: 'En suivant une exécution en direct, chaque étape passe le relais à la suivante, au rythme du serveur.',
    duration: '900 ms par étape. Si le serveur va plus vite, l’étape suivante prend la main.',
    curves: 'Ressort, ressort doux, standard',
    phases: [
      ['Le serveur annonce l’étape suivante', '0 ms : l’état et le mot changent tout de suite'],
      ['Le lien se remplit', '0 → 900 ms, ressort'],
      ['« Réussie » remplace « En cours »', '0 → 900 ms, ressort'],
      ['La goutte en cours tremble', '200 → 1400 ms, standard, en boucle'],
    ],
    reduced: [
      'Le lien change de couleur sans s’étirer, la goutte ne tremble pas.',
      'Les mots changent sur place : « En file », « En cours », « Réussie ».',
      'VoiceOver et TalkBack annoncent poliment l’étape en cours.',
    ],
    never: [
      'L’affichage suit le serveur : une animation en cours est remplacée.',
      'On peut quitter l’écran à tout moment, l’exécution continue.',
      'À la fin, « Fait. » s’affiche avec un bouton tout de suite actif.',
    ],
  },
  en: {
    title: 'A run moving on',
    lead: 'While a run is followed live, each step hands over to the next one, at the pace of the server.',
    duration: '900 ms a step. If the server is faster, the next step takes over.',
    curves: 'Spring, soft spring, standard',
    phases: [
      ['The server announces the next step', '0 ms: state and word change at once'],
      ['The link fills', '0 → 900 ms, spring'],
      ['“Succeeded” replaces “Running”', '0 → 900 ms, spring'],
      ['The running drop trembles', '200 → 1400 ms, standard, in a loop'],
    ],
    reduced: [
      'The link changes colour without stretching, the drop does not tremble.',
      'The words change in place: “Queued”, “Running”, “Succeeded”.',
      'VoiceOver and TalkBack politely announce the running step.',
    ],
    never: [
      'The screen follows the server: a running animation is replaced.',
      'You can leave at any time, the run goes on.',
      'At the end, “Done.” shows with a button that works at once.',
    ],
  },
};

const words = {
  fr: {
    list: 'Étapes de l’exécution',
    steps: [
      'Une release est publiée',
      'Message dans #annonces',
      'Mail aux testeurs',
      'Événement « Déploiement »',
    ],
    states: { queued: 'En file', running: 'En cours', succeeded: 'Réussie' },
    progress: (n: number) => `Étape ${n} sur 4 en cours`,
    success: 'Exécution réussie',
    done: 'Fait.',
    see: 'Voir l’exécution',
  },
  en: {
    list: 'Steps of the run',
    steps: [
      'A release is published',
      'Message in #announcements',
      'Email to the testers',
      '“Deployment” event',
    ],
    states: { queued: 'Queued', running: 'Running', succeeded: 'Succeeded' },
    progress: (n: number) => `Step ${n} of 4 running`,
    success: 'Run succeeded',
    done: 'Done.',
    see: 'See the run',
  },
};

const marks: readonly ServiceId[] = ['gh', 'di', 'gm', 'gc'];

/** How long the sample server takes for one step. */
const pace = 1400;

function Demo() {
  const t = useCopy(words);
  const go = useGo();
  const [at, setAt] = useState(0);
  const isDone = at >= marks.length;
  useEffect(() => {
    if (isDone) return;
    const id = setTimeout(() => setAt(at + 1), pace);
    return () => clearTimeout(id);
  }, [at, isDone]);
  const said = isDone ? t.success : t.progress(at + 1);
  useEffect(() => {
    AccessibilityInfo.announceForAccessibility(said);
  }, [said]);
  return (
    <View style={{ gap: 12 }}>
      <View accessibilityLiveRegion="polite">
        <Text variant="strong">{said}</Text>
      </View>
      <RunTimeline
        label={t.list}
        steps={marks.map((id, i) => {
          const state: RunState = i < at ? 'succeeded' : i === at ? 'running' : 'queued';
          return {
            id,
            title: t.steps[i] ?? '',
            state,
            stateLabel: t.states[state as keyof typeof t.states],
            mark: <Mark id={id} size="md" />,
          };
        })}
      />
      {isDone && (
        <View style={{ gap: 12 }}>
          <ScreenTitle size="xs">{t.done}</ScreenTitle>
          <Button
            label={t.see}
            icon={runStatus.succeeded.icon}
            isFullWidth
            onPress={() => go('run')}
          />
        </View>
      )}
    </View>
  );
}

function AnimRunPhone(props: AnimScreenProps) {
  return (
    <AnimPhone {...props} rules={rules}>
      <Demo />
    </AnimPhone>
  );
}

const meta = {
  title: 'Mobile/Screens/AnimRun',
  component: AnimRunPhone,
  parameters: screenParameters,
} satisfies Meta<typeof AnimRunPhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ReducedIos: Story = { args: { platform: 'ios', isReduced: true } };
export const ReducedAndroid: Story = { args: { platform: 'android', isReduced: true } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

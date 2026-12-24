import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, CirclePause } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { AreaCard, AreaStack } from '../components/AreaCard';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { AnimPhone, type AnimScreenProps, type Rules } from './anim-parts';
import { areas } from './area-sample';
import { screenParameters, useCopy, useLang } from './frame';

const rules: Record<'fr' | 'en', Rules> = {
  fr: {
    title: 'Activer un AREA',
    lead: 'Un tap sur l’interrupteur : le sirop remplit le bloc depuis l’interrupteur et déborde sur le suivant.',
    duration: '620 ms : le bloc est plein, les gouttes finissent derrière, sans rien bloquer.',
    curves: 'Standard, ressort, ressort doux',
    phases: [
      ['Le tap est pris en compte', '0 ms : état et mot, tout de suite'],
      ['Le pouce glisse', '0 → 720 ms, ressort doux'],
      ['Le sirop remplit le bloc', '0 → 620 ms, standard'],
      ['« Actif » apparaît', '0 → 900 ms, ressort'],
      ['Les gouttes coulent', '160 → 1260 ms, ressort, 70 ms entre deux gouttes'],
    ],
    reduced: [
      'Pas de cercle ni de ressort : la couleur arrive sans mouvement.',
      'Le pouce change de côté d’un coup, les gouttes ne coulent pas.',
      'Le mot « Actif » change en même temps que la couleur.',
    ],
    never: [
      'L’état change dès le tap : « Actif » est vrai avant l’animation.',
      'Un deuxième tap repart de là où elle en est, dans l’autre sens.',
      'Le reste de la liste reste utilisable.',
    ],
  },
  en: {
    title: 'Turn on an AREA',
    lead: 'One tap on the switch: the syrup fills the block from the switch and drips onto the next one.',
    duration: '620 ms: the block is full, the drops finish behind it without blocking anything.',
    curves: 'Standard, spring, soft spring',
    phases: [
      ['The tap is taken', '0 ms: state and word, at once'],
      ['The thumb slides', '0 → 720 ms, soft spring'],
      ['The syrup fills the block', '0 → 620 ms, standard'],
      ['“Active” appears', '0 → 900 ms, spring'],
      ['The drops run', '160 → 1260 ms, spring, 70 ms between two drops'],
    ],
    reduced: [
      'No circle and no spring: the colour arrives without motion.',
      'The thumb changes side at once, the drops do not run.',
      'The word “Active” changes with the colour.',
    ],
    never: [
      'The state changes on the tap: “Active” is true before the animation.',
      'A second tap starts from where it is, the other way.',
      'The rest of the list stays usable.',
    ],
  },
};

const words = {
  fr: { list: 'Démonstration', active: 'Actif', paused: 'En pause', enable: 'Activer' },
  en: { list: 'Demonstration', active: 'Active', paused: 'Paused', enable: 'Turn on' },
};

function Demo() {
  const t = useCopy(words);
  const [lang] = useLang();
  const [isOn, setOn] = useState(false);
  const [isTouched, setTouched] = useState(false);
  // It turns itself on once, unless the person was faster.
  useEffect(() => {
    if (isTouched) return;
    const id = setTimeout(() => setOn(true), 900);
    return () => clearTimeout(id);
  }, [isTouched]);
  const artist = areas[lang].artist;
  return (
    <AreaStack label={t.list}>
      <AreaCard
        key="artist"
        name={artist.name}
        tone="litchi"
        isPaused={!isOn}
        chain={null}
        meta={artist.meta}
        status={
          <StatusBadge
            {...(isOn
              ? { kind: 'ok', icon: CircleCheck, label: t.active }
              : { kind: 'neutral', icon: CirclePause, label: t.paused })}
          />
        }
        actions={
          <Switch
            label={`${t.enable} ${artist.name}`}
            isSelected={isOn}
            onChange={(next) => {
              setTouched(true);
              setOn(next);
            }}
          />
        }
      />
      <AreaCard key="issues" name={areas[lang].issues.name} isPaused chain={null} />
    </AreaStack>
  );
}

function AnimActivatePhone(props: AnimScreenProps) {
  return (
    <AnimPhone {...props} rules={rules}>
      <Demo />
    </AnimPhone>
  );
}

const meta = {
  title: 'Mobile/Screens/AnimActivate',
  component: AnimActivatePhone,
  parameters: screenParameters,
} satisfies Meta<typeof AnimActivatePhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ReducedIos: Story = { args: { platform: 'ios', isReduced: true } };
export const ReducedAndroid: Story = { args: { platform: 'android', isReduced: true } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { useEffect } from 'react';
import { View } from 'react-native';
import { AnimPhone, type AnimScreenProps, type Rules } from './anim-parts';
import { screenParameters } from './frame';
import { setTwitchConnected } from './services-sample';
import { TwitchCard } from './twitch-card';

const rules: Record<'fr' | 'en', Rules> = {
  fr: {
    title: 'Un service connecté',
    lead: 'Au retour du navigateur, le bloc passe du rouge au vert, et la goutte du service retombe à sa place.',
    duration: '680 ms : le bloc est vert, goutte et éclats finissent derrière.',
    curves: 'Standard, ressort, éclats',
    phases: [
      ['Retour du navigateur', '0 ms : « Connecté » est déjà vrai'],
      ['Le vert remplit le bloc depuis le bouton', '0 → 680 ms, standard'],
      ['La goutte Twitch retombe', '0 → 900 ms, ressort'],
      ['Quelques éclats de sirop', '0 → 900 ms'],
      ['La phrase de confirmation monte', '70 → 970 ms, ressort'],
    ],
    reduced: [
      'Le bloc devient vert en fondu de 150 ms, sans cercle.',
      'Pas de chute, pas d’éclats : la goutte est déjà à sa place.',
      'La phrase de confirmation est annoncée.',
    ],
    never: [
      'Rien n’attend la fin de l’animation : tout répond tout de suite.',
      'Si l’autorisation échoue, le bloc reste rouge et l’erreur s’écrit dessous.',
      'L’effet ne joue qu’une fois, au retour du navigateur.',
    ],
  },
  en: {
    title: 'A service connected',
    lead: 'Back from the browser, the block turns from red to green, and the drop of the service falls back in place.',
    duration: '680 ms: the block is green, the drop and the sparks finish behind it.',
    curves: 'Standard, spring, sparks',
    phases: [
      ['Back from the browser', '0 ms: “Connected” is already true'],
      ['The green fills the block from the button', '0 → 680 ms, standard'],
      ['The Twitch drop falls back', '0 → 900 ms, spring'],
      ['A few sparks of syrup', '0 → 900 ms'],
      ['The confirmation sentence rises', '70 → 970 ms, spring'],
    ],
    reduced: [
      'The block turns green with a 150 ms fade, without a circle.',
      'No fall, no sparks: the drop is already in place.',
      'The confirmation sentence is announced.',
    ],
    never: [
      'Nothing waits for the end of the animation: everything answers at once.',
      'If the access is refused, the block stays red and the error is written under it.',
      'The effect plays once, back from the browser.',
    ],
  },
};

function Demo() {
  // Each replay starts from the broken connection.
  useEffect(() => {
    setTwitchConnected(false);
  }, []);
  return (
    <View>
      <TwitchCard />
    </View>
  );
}

function AnimServicePhone(props: AnimScreenProps) {
  return (
    <AnimPhone {...props} rules={rules}>
      <Demo />
    </AnimPhone>
  );
}

const meta = {
  title: 'Mobile/Screens/AnimService',
  component: AnimServicePhone,
  parameters: screenParameters,
} satisfies Meta<typeof AnimServicePhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ReducedIos: Story = { args: { platform: 'ios', isReduced: true } };
export const ReducedAndroid: Story = { args: { platform: 'android', isReduced: true } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

import { palette } from '@area/ui-tokens';
import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, Hourglass, Mail, RotateCw } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Text as NativeText, View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { HeroPanel } from '../components/HeroPanel';
import { Link } from '../components/Link';
import { ScreenTitle } from '../components/ScreenTitle';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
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
    back: 'Retour à l’inscription',
    waiting: 'En attente du clic',
    done: 'Adresse confirmée',
    title: 'Regarde tes\u00a0mails',
    sent: 'On a envoyé un lien à ',
    explain:
      'Ouvre-le sur ce téléphone ou ailleurs : cet écran passe à la suite tout seul dès que c’est fait.',
    ios: 'Ouvrir Mail',
    android: 'Ouvrir la messagerie',
    resendIn: (time: string) => `Renvoyer le lien dans ${time}`,
    resend: 'Renvoyer le lien',
    resent: 'Le lien est reparti.',
    wrong: 'Ce n’est pas la bonne adresse ?',
    region: 'Messages',
    close: 'Fermer',
  },
  en: {
    back: 'Back to sign up',
    waiting: 'Waiting for your click',
    done: 'Address confirmed',
    title: 'Check your mail',
    sent: 'We sent a link to ',
    explain:
      'Open it on this phone or elsewhere: this screen moves on by itself as soon as it is done.',
    ios: 'Open Mail',
    android: 'Open the mail app',
    resendIn: (time: string) => `Send the link again in ${time}`,
    resend: 'Send the link again',
    resent: 'The link is on its way again.',
    wrong: 'Not the right address?',
    region: 'Messages',
    close: 'Close',
  },
};

/** The wait for the click on the link sent by e-mail. */
export function ConfirmScreen({
  platform,
  lang,
  wait = 41,
}: {
  platform: PhonePlatform;
  lang?: Lang;
  /** Seconds before the link can be sent again. */
  wait?: number;
}) {
  const [toasts] = useState(createToasts);
  return (
    <PhoneFrame
      platform={platform}
      barColor={palette.cassis}
      {...(lang && { lang })}
      overlay={<Toasts toasts={toasts} />}
    >
      <Waiting platform={platform} wait={wait} onResent={(message) => toasts.show({ message })} />
    </PhoneFrame>
  );
}

function Toasts({ toasts }: { toasts: ReturnType<typeof createToasts> }) {
  const words = useCopy(copy);
  return (
    <ToastRegion toasts={toasts} label={words.region} closeLabel={words.close} bottomOffset={40} />
  );
}

function Waiting({
  platform,
  wait,
  onResent,
}: {
  platform: PhonePlatform;
  wait: number;
  onResent: (message: string) => void;
}) {
  const words = useCopy(copy);
  const go = useGo();
  const [left, setLeft] = useState(wait);
  const [isMailOpen, setMailOpen] = useState(false);
  const [isConfirmed, setConfirmed] = useState(false);
  useEffect(() => {
    if (left === 0) return;
    const timer = setTimeout(() => setLeft(left - 1), 1000);
    return () => clearTimeout(timer);
  }, [left]);
  // In the sample, the link is clicked a few seconds after the mail is opened.
  useEffect(() => {
    if (!isMailOpen) return;
    const click = setTimeout(() => setConfirmed(true), 2500);
    return () => clearTimeout(click);
  }, [isMailOpen]);
  useEffect(() => {
    if (!isConfirmed) return;
    const next = setTimeout(() => go('home'), 1500);
    return () => clearTimeout(next);
  }, [isConfirmed, go]);
  const time = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`;
  return (
    <HeroPanel
      color={isConfirmed ? 'pistache' : 'curacao'}
      topInset={phones[platform].top}
      header={
        <>
          <AppBar
            onBack={() => go('signup')}
            backLabel={words.back}
            color={palette.cassis}
            trailing={
              <StatusBadge
                kind="ink"
                icon={isConfirmed ? CircleCheck : Hourglass}
                label={isConfirmed ? words.done : words.waiting}
              />
            }
          />
          <View style={{ marginTop: 40 }}>
            <ScreenTitle size="sm">{words.title}</ScreenTitle>
          </View>
        </>
      }
    >
      <Text variant="strong">
        {words.sent}
        <NativeText style={{ fontWeight: '800' }}>lea@example.com</NativeText>.
      </Text>
      <Text tone="muted">{words.explain}</Text>
      <View style={{ flex: 1 }} />
      <Button
        label={platform === 'ios' ? words.ios : words.android}
        icon={Mail}
        isFullWidth
        onPress={() => setMailOpen(true)}
      />
      <Button
        label={left > 0 ? words.resendIn(time) : words.resend}
        icon={RotateCw}
        variant="soft"
        isFullWidth
        isDisabled={left > 0}
        onPress={() => {
          onResent(words.resent);
          setLeft(41);
        }}
      />
      <View style={{ flexDirection: 'row', justifyContent: 'center' }}>
        <Link href="#signup" onPress={() => go('signup')}>
          {words.wrong}
        </Link>
      </View>
    </HeroPanel>
  );
}

const meta = {
  title: 'Mobile/Screens/Confirm',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <ConfirmScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <ConfirmScreen platform="android" /> };
export const ResendIos: StoryObj = { render: () => <ConfirmScreen platform="ios" wait={0} /> };
export const EnglishAndroid: StoryObj = {
  render: () => <ConfirmScreen platform="android" lang="en" />,
};

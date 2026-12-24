import { palette } from '@area/ui-tokens';
import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  CircleAlert,
  CircleCheck,
  LoaderCircle,
  RotateCw,
  Server,
  ServerCog,
} from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Text as NativeText, View } from 'react-native';
import { Button } from '../components/Button';
import { HeroPanel } from '../components/HeroPanel';
import { Icon } from '../components/Icon';
import { Link } from '../components/Link';
import { Logo } from '../components/Logo';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServerSummary } from '../components/ServerSummary';
import { Spinner } from '../components/Spinner';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { useTheme } from '../theme';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  phones,
  screenParameters,
  useCopy,
  useGo,
} from './frame';

const proposed = 'https://area.example.com';
const unreachable = 'https://area.example.org';

const copy = {
  fr: {
    title: {
      idle: 'Ton serveur',
      verifying: 'On cherche ton serveur',
      ok: 'Serveur trouvé',
      ko: 'Pas de réponse',
    },
    state: {
      idle: 'À vérifier',
      verifying: 'Vérification en cours',
      ok: 'Serveur trouvé',
      ko: 'Injoignable',
    },
    intro:
      'AREA tourne sur un serveur. L’adresse proposée convient le plus souvent ; ton équipe peut t’en donner une autre.',
    field: 'Adresse du serveur',
    contacting: (host: string) => `On contacte ${host}. Ça prend quelques secondes.`,
    error:
      'Ce serveur ne répond pas. Vérifie l’adresse, ou ta connexion à internet, puis réessaie.',
    found: 'AREA 1.4 répond, avec 7 services.',
    check: 'Vérifier',
    checking: 'Vérification…',
    retry: 'Réessayer',
    next: 'Continuer',
    back: 'Revenir à l’adresse proposée',
  },
  en: {
    title: {
      idle: 'Your server',
      verifying: 'Looking for your server',
      ok: 'Server found',
      ko: 'No answer',
    },
    state: { idle: 'To check', verifying: 'Checking', ok: 'Server found', ko: 'Unreachable' },
    intro:
      'AREA runs on a server. The suggested address is usually right; your team may give you another one.',
    field: 'Server address',
    contacting: (host: string) => `Contacting ${host}. It takes a few seconds.`,
    error:
      'This server does not answer. Check the address, or your internet connection, then try again.',
    found: 'AREA 1.4 answers, with 7 services.',
    check: 'Check',
    checking: 'Checking…',
    retry: 'Try again',
    next: 'Continue',
    back: 'Back to the suggested address',
  },
};

const services = [
  { mark: 'Gh', name: 'GitHub', color: 'cassis', provider: 'github' },
  { mark: 'Di', name: 'Discord', color: 'curacao', provider: 'discord' },
  { mark: 'Go', name: 'Google', color: 'mandarine', provider: 'google' },
  { mark: 'Ms', name: 'Microsoft', color: 'curacao', provider: 'microsoft' },
  { mark: 'Sp', name: 'Spotify', color: 'pistache', provider: 'spotify' },
  { mark: 'Tw', name: 'Twitch', color: 'litchi', provider: 'twitch' },
  { mark: 'Wh', name: 'Webhook', color: 'orgeat' },
] as const;

export type Phase = 'idle' | 'verifying' | 'ok' | 'ko';

const colors = {
  idle: 'curacao',
  verifying: 'mandarine',
  ok: 'pistache',
  ko: 'grenadine',
} as const;
const icons = { idle: ServerCog, verifying: LoaderCircle, ok: CircleCheck, ko: CircleAlert };

/** The only server of the sample that answers is one under example.com. */
const answers = (address: string) =>
  /^https:\/\/([a-z0-9-]+\.)*example\.com(:\d+)?\/?$/i.test(address.trim());

/** The first launch: the address of the server is checked before anything else. */
export function ServerScreen({
  platform,
  lang,
  start = 'verifying',
  isStill = false,
}: {
  platform: PhonePlatform;
  lang?: Lang;
  start?: Phase;
  /** Keeps the check running, to look at it. */
  isStill?: boolean;
}) {
  return (
    <PhoneFrame platform={platform} barColor={palette.cassis} {...(lang && { lang })}>
      <ServerForm platform={platform} start={start} isStill={isStill} />
    </PhoneFrame>
  );
}

function ServerForm({
  platform,
  start,
  isStill,
}: {
  platform: PhonePlatform;
  start: Phase;
  isStill: boolean;
}) {
  const words = useCopy(copy);
  const go = useGo();
  const theme = useTheme();
  const [address, setAddress] = useState(start === 'ko' ? unreachable : proposed);
  const [phase, setPhase] = useState<Phase>(start);
  useEffect(() => {
    if (phase !== 'verifying' || isStill) return;
    const timer = setTimeout(() => setPhase(answers(address) ? 'ok' : 'ko'), 1600);
    return () => clearTimeout(timer);
  }, [phase, isStill, address]);
  const edit = (value: string) => {
    setAddress(value);
    setPhase('idle');
  };
  const host = address.replace(/^https?:\/\//, '').replace(/\/.*$/, '');
  const mark =
    phase === 'verifying' ? (
      <Spinner label={words.checking} />
    ) : phase === 'ok' ? (
      <Icon icon={CircleCheck} color={theme.colors.success} />
    ) : undefined;
  return (
    <HeroPanel
      color={colors[phase]}
      topInset={phones[platform].top}
      header={
        <>
          <View
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              justifyContent: 'space-between',
              minHeight: 48,
            }}
          >
            <Logo />
            <StatusBadge kind="ink" icon={icons[phase]} label={words.state[phase]} />
          </View>
          <View style={{ marginTop: 40 }}>
            <ScreenTitle size="sm">{words.title[phase]}</ScreenTitle>
          </View>
        </>
      }
    >
      <Text variant="strong">{words.intro}</Text>
      <TextField
        label={words.field}
        type="url"
        autoComplete="url"
        icon={Server}
        value={address}
        onChange={edit}
        {...(phase === 'verifying' && { hint: words.contacting(host) })}
        {...(phase === 'ko' && { error: words.error })}
        {...(mark && {
          action: (
            <View style={{ width: 44, alignItems: 'center', justifyContent: 'center' }}>
              {mark}
            </View>
          ),
        })}
      />
      {phase === 'ok' && <ServerSummary title={words.found} services={services} />}
      <View style={{ flex: 1 }} />
      {phase === 'verifying' && (
        <Button label={words.checking} isFullWidth isPending pendingLabel={words.checking} />
      )}
      {phase === 'idle' && (
        <Button
          label={words.check}
          isFullWidth
          isDisabled={address.trim() === ''}
          onPress={() => setPhase('verifying')}
        />
      )}
      {phase === 'ok' && <Button label={words.next} isFullWidth onPress={() => go('signin')} />}
      {phase === 'ko' && (
        <>
          <Button
            label={words.retry}
            icon={RotateCw}
            isFullWidth
            onPress={() => setPhase('verifying')}
          />
          <View style={{ flexDirection: 'row', justifyContent: 'center' }}>
            <Link
              href={proposed}
              onPress={() => {
                setAddress(proposed);
                setPhase('verifying');
              }}
            >
              <NativeText>{words.back}</NativeText>
            </Link>
          </View>
        </>
      )}
    </HeroPanel>
  );
}

const meta = {
  title: 'Mobile/Screens/Server',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

/** Checks the proposed address, then finds the server. */
export const Ios: StoryObj = { render: () => <ServerScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <ServerScreen platform="android" /> };
export const VerifyingIos: StoryObj = { render: () => <ServerScreen platform="ios" isStill /> };
export const VerifyingAndroid: StoryObj = {
  render: () => <ServerScreen platform="android" isStill />,
};
export const FoundIos: StoryObj = { render: () => <ServerScreen platform="ios" start="ok" /> };
export const FoundAndroid: StoryObj = {
  render: () => <ServerScreen platform="android" start="ok" />,
};
export const UnreachableIos: StoryObj = {
  render: () => <ServerScreen platform="ios" start="ko" />,
};
export const UnreachableAndroid: StoryObj = {
  render: () => <ServerScreen platform="android" start="ko" />,
};
export const EnglishIos: StoryObj = { render: () => <ServerScreen platform="ios" lang="en" /> };

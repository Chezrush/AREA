import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  CircleCheck,
  CirclePause,
  ExternalLink,
  LoaderCircle,
  Monitor,
  RefreshCw,
  Store,
  Unplug,
  WifiOff,
} from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AreaCard, AreaStack } from '../components/AreaCard';
import { Button } from '../components/Button';
import { EmptyState } from '../components/EmptyState';
import { FlowChain } from '../components/FlowChain';
import { Icon } from '../components/Icon';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { ScreenTitle } from '../components/ScreenTitle';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
import { type AreaId, areas, chain, tones, useSession } from './area-sample';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
  useLang,
  useLater,
} from './frame';

const copy = {
  fr: {
    allGood: 'Tout roule',
    needs: '1\u00a0AREA a\u00a0besoin de\u00a0toi',
    offline: 'Hors connexion',
    none: 'Pas encore d’AREA',
    list: 'Mes AREA',
    enable: (name: string) => `Activer ${name}`,
    running: 'En cours',
    active: 'Actif',
    paused: 'En pause',
    broken: 'À reconnecter',
    failedAt: 'Échec lundi à 20:15',
    reconnect: 'Reconnecter Twitch',
    connecting: 'Connexion à Twitch',
    reconnected: 'Twitch est reconnecté.',
    footStart: 'Pour créer ou modifier un AREA, ouvre ',
    footEnd: ' sur un ordinateur. Ici, tu actives, tu mets en pause et tu suis.',
    address: 'area.example.com',
    offlineTitle: 'Pas de connexion',
    offlineBody:
      'Tu vois ce qui était affiché à 14:32. Les interrupteurs reviennent avec la connexion.',
    retry: 'Réessayer',
    retrying: 'Nouvelle tentative',
    back: 'La connexion est revenue.',
    emptyTitle: 'Un AREA se crée sur le web, dans le builder.',
    emptyBody:
      'Il apparaîtra ici tout seul. Tu pourras l’activer, le mettre en pause et voir chaque exécution depuis ton téléphone.',
    openWeb: 'Ouvrir AREA sur le web',
    templates: 'Voir les modèles',
    opening: 'Ouverture de area.example.com dans le navigateur.',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    allGood: 'All good',
    needs: '1 AREA needs you',
    offline: 'Offline',
    none: 'No AREA yet',
    list: 'My AREAs',
    enable: (name: string) => `Turn on ${name}`,
    running: 'Running',
    active: 'Active',
    paused: 'Paused',
    broken: 'Reconnect',
    failedAt: 'Failed Monday at 20:15',
    reconnect: 'Reconnect Twitch',
    connecting: 'Connecting to Twitch',
    reconnected: 'Twitch is connected again.',
    footStart: 'To create or edit an AREA, open ',
    footEnd: ' on a computer. Here you turn them on, pause them and follow them.',
    address: 'area.example.com',
    offlineTitle: 'No connection',
    offlineBody: 'This is what was shown at 14:32. The switches come back with the connection.',
    retry: 'Try again',
    retrying: 'Trying again',
    back: 'You are online again.',
    emptyTitle: 'AREAs are created on the web, in the builder.',
    emptyBody:
      'They show up here on their own. You can turn them on, pause them and see each run from your phone.',
    openWeb: 'Open AREA on the web',
    templates: 'See the templates',
    opening: 'Opening area.example.com in the browser.',
    toasts: 'Messages',
    close: 'Close',
  },
} as const;

interface Props {
  platform: PhonePlatform;
  state?: 'default' | 'attention' | 'offline' | 'empty';
  lang?: Lang;
}

function HomeContent({ state = 'default' }: Pick<Props, 'state'>) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const { paused, setActive, open } = useSession();
  const [toasts] = useState(createToasts);
  const [isBroken, setBroken] = useState(state === 'attention');
  const [isConnecting, setConnecting] = useState(false);
  const [isOffline, setOffline] = useState(state === 'offline');
  const [isRetrying, setRetrying] = useState(false);

  const later = useLater();
  const reconnect = () => {
    setConnecting(true);
    later(() => {
      setConnecting(false);
      setBroken(false);
      toasts.show({ kind: 'success', message: t.reconnected });
    }, 1500);
  };
  const retry = () => {
    setRetrying(true);
    later(() => {
      setRetrying(false);
      setOffline(false);
      toasts.show({ kind: 'success', message: t.back });
    }, 1200);
  };

  const card = (id: AreaId) => {
    const area = areas[lang][id];
    const needs = id === 'twitch' && isBroken;
    const isPaused = paused[id];
    const badge = needs
      ? ({ kind: 'bad', icon: Unplug, label: t.broken } as const)
      : isPaused
        ? ({ kind: 'neutral', icon: CirclePause, label: t.paused } as const)
        : id === 'release'
          ? ({ kind: 'live', icon: LoaderCircle, label: t.running } as const)
          : ({ kind: 'ok', icon: CircleCheck, label: t.active } as const);
    const flow =
      id === 'release' ? (
        <FlowChain
          steps={chain(
            area.steps.map((step) => step.id),
            lang,
          )}
          summary={area.summary}
          {...(!isPaused && { activeIndex: 3 })}
          isOff={isPaused}
        />
      ) : needs ? (
        <FlowChain
          steps={chain(['tw', 'di'], lang)}
          summary={area.summary}
          isDisconnected
          isConnecting={isConnecting}
        />
      ) : null;
    return (
      <AreaCard
        key={id}
        name={area.name}
        tone={tones[id]}
        onPress={() => {
          open(id);
          go('areadetail');
        }}
        isPaused={isPaused}
        needsAction={needs}
        chain={flow}
        status={<StatusBadge {...badge} />}
        meta={needs ? t.failedAt : area.meta}
        {...(!needs && {
          actions: (
            <Switch
              label={t.enable(area.name)}
              isSelected={!isPaused}
              isDisabled={isOffline}
              onChange={(isActive) => setActive(id, isActive)}
            />
          ),
        })}
        {...(needs && {
          callToAction: (
            <Button
              label={t.reconnect}
              variant="cassis"
              isFullWidth
              isPending={isConnecting}
              pendingLabel={t.connecting}
              onPress={reconnect}
            />
          ),
        })}
      />
    );
  };
  // What needs someone comes first.
  const order: AreaId[] = isBroken
    ? ['twitch', 'release', 'issues', 'artist']
    : ['release', 'issues', 'twitch', 'artist'];

  return (
    <>
      <PhoneScroll style={{ gap: 20 }}>
        {state === 'empty' ? (
          <>
            <ScreenTitle size="md">{t.none}</ScreenTitle>
            <EmptyState
              title={t.emptyTitle}
              body={t.emptyBody}
              action={
                <>
                  <Button
                    label={t.openWeb}
                    icon={ExternalLink}
                    isFullWidth
                    onPress={() => toasts.show({ message: t.opening })}
                  />
                  <Button
                    label={t.templates}
                    icon={Store}
                    variant="soft"
                    isFullWidth
                    onPress={() => go('store')}
                  />
                </>
              }
            />
          </>
        ) : (
          <>
            {isOffline ? (
              <View style={{ paddingTop: 70 }}>
                <ScreenTitle size="md">{t.offline}</ScreenTitle>
              </View>
            ) : isBroken ? (
              <ScreenTitle size="md">{t.needs}</ScreenTitle>
            ) : (
              <ScreenTitle size="xl">{t.allGood}</ScreenTitle>
            )}
            {isOffline && (
              <Notice
                kind="warning"
                icon={WifiOff}
                title={t.offlineTitle}
                body={t.offlineBody}
                action={
                  <Button
                    label={t.retry}
                    icon={RefreshCw}
                    size="sm"
                    variant="soft"
                    isPending={isRetrying}
                    pendingLabel={t.retrying}
                    onPress={retry}
                  />
                }
              />
            )}
            <AreaStack label={t.list} isStale={isOffline}>
              {order.map(card)}
            </AreaStack>
            <View style={{ flexDirection: 'row', gap: 12, paddingHorizontal: 6, paddingTop: 24 }}>
              <Icon icon={Monitor} size="sm" />
              <View style={{ flex: 1 }}>
                <Text variant="label" tone="muted">
                  {t.footStart}
                  <Link href="https://area.example.com" isInline>
                    {t.address}
                  </Link>
                  {t.footEnd}
                </Text>
              </View>
            </View>
          </>
        )}
      </PhoneScroll>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function HomeScreen({ platform, state, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="home" {...(lang && { lang })}>
      <HomeContent {...(state && { state })} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Home',
  component: HomeScreen,
  parameters: screenParameters,
} satisfies Meta<typeof HomeScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const AttentionIos: Story = { args: { platform: 'ios', state: 'attention' } };
export const AttentionAndroid: Story = { args: { platform: 'android', state: 'attention' } };
export const OfflineIos: Story = { args: { platform: 'ios', state: 'offline' } };
export const OfflineAndroid: Story = { args: { platform: 'android', state: 'offline' } };
export const EmptyIos: Story = { args: { platform: 'ios', state: 'empty' } };
export const EmptyAndroid: Story = { args: { platform: 'android', state: 'empty' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

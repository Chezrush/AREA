import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, CirclePause, ExternalLink, LoaderCircle, Plus } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { Text as NativeText, View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { CheckList } from '../components/CheckList';
import { List, ListRow } from '../components/ListRow';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { Sheet } from '../components/Sheet';
import { StatusBadge } from '../components/StatusBadge';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts, type Toasts } from '../components/toasts';
import { poster, useTheme } from '../theme';
import { type AreaId, areas, useSession } from './area-sample';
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
import {
  AccountDrop,
  type AccountId,
  accountIds,
  accounts,
  setTwitchConnected,
  usesTwitch,
  useTwitchConnected,
} from './services-sample';
import { TwitchCard } from './twitch-card';

const copy = {
  fr: {
    back: 'Retour au profil',
    title: 'Mes services',
    intro: 'Les comptes qu’AREA utilise pour toi.',
    toReconnect: 'À reconnecter',
    connectedList: 'Connectés',
    count: (n: number) => `${n} AREA`,
    other: 'Connecter un autre service',
    inStore: 'Dans le Store',
    connected: 'Connecté',
    canDo: 'Ce qu’AREA peut y faire',
    allowed: 'Autorisé',
    denied: 'Refusé',
    depend: (n: number) => (n === 1 ? '1 AREA en dépend' : `${n} AREA en dépendent`),
    running: 'En cours',
    active: 'Actif',
    paused: 'En pause',
    web: (name: string) =>
      `Pour changer de compte ou déconnecter ${name}, passe par le web : il t’indique les AREA qui seront mis en pause.`,
    manage: 'Gérer sur le web',
    opening: 'Ouverture de area.example.com dans le navigateur.',
    close: 'Fermer',
    toasts: 'Messages',
  },
  en: {
    back: 'Back to the profile',
    title: 'My services',
    intro: 'The accounts AREA uses for you.',
    toReconnect: 'To reconnect',
    connectedList: 'Connected',
    count: (n: number) => (n === 1 ? '1 AREA' : `${n} AREAs`),
    other: 'Connect another service',
    inStore: 'In the Store',
    connected: 'Connected',
    canDo: 'What AREA can do there',
    allowed: 'Allowed',
    denied: 'Refused',
    depend: (n: number) => (n === 1 ? '1 AREA depends on it' : `${n} AREAs depend on it`),
    running: 'Running',
    active: 'Active',
    paused: 'Paused',
    web: (name: string) =>
      `To change the account or disconnect ${name}, use the web: it tells you which AREAs will be paused.`,
    manage: 'Manage on the web',
    opening: 'Opening area.example.com in the browser.',
    close: 'Close',
    toasts: 'Messages',
  },
} as const;

interface Props {
  platform: PhonePlatform;
  state?: 'default' | 'sheet' | 'connected' | 'refused';
  lang?: Lang;
}

function Dependents({ ids }: { ids: readonly AreaId[] }) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const { paused, open } = useSession();
  const isTwitchConnected = useTwitchConnected();
  return (
    <List isBare label={t.depend(ids.length)}>
      {ids.map((id) => {
        const isWaiting = !isTwitchConnected && usesTwitch.includes(id);
        const badge =
          paused[id] || isWaiting
            ? ({ kind: 'neutral', icon: CirclePause, label: t.paused } as const)
            : id === 'release'
              ? ({ kind: 'live', icon: LoaderCircle, label: t.running } as const)
              : ({ kind: 'ok', icon: CircleCheck, label: t.active } as const);
        return (
          <ListRow
            key={id}
            title={areas[lang][id].name}
            trailing={<StatusBadge {...badge} />}
            hasChevron={false}
            onPress={() => {
              open(id);
              go('areadetail');
            }}
          />
        );
      })}
    </List>
  );
}

function AccountSheet({
  id,
  toasts,
  onClose,
}: {
  id: AccountId;
  toasts: Toasts;
  onClose: () => void;
}) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const { colors } = useTheme();
  const { name, account, since, can, areas: used } = accounts[id];
  return (
    <Sheet
      isOpen
      onOpenChange={onClose}
      title={name}
      closeLabel={t.close}
      header={
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 14 }}>
          <AccountDrop id={id} size="lg" />
          <View style={{ flexGrow: 1, flexShrink: 1, flexBasis: 140 }}>
            <NativeText accessibilityRole="header" style={[poster(44), { color: colors.ink }]}>
              {name}
            </NativeText>
            <Text variant="label">
              {account[lang]} · {since[lang]}
            </Text>
          </View>
          <StatusBadge kind="ok" icon={CircleCheck} label={t.connected} isBare />
        </View>
      }
    >
      <View style={{ gap: 8 }}>
        <Text variant="caption" tone="muted">
          {t.canDo}
        </Text>
        <CheckList
          allowedLabel={t.allowed}
          deniedLabel={t.denied}
          items={can[lang].map((label) => ({ label }))}
        />
      </View>
      <View>
        <Text variant="caption" tone="muted">
          {t.depend(used.length)}
        </Text>
        <Dependents ids={used} />
      </View>
      <Text variant="label" tone="muted">
        {t.web(name)}
      </Text>
      <Button
        label={t.manage}
        variant="line"
        icon={ExternalLink}
        isFullWidth
        onPress={() => {
          onClose();
          toasts.show({ message: t.opening });
        }}
      />
    </Sheet>
  );
}

function ServicesPhone({ platform, state = 'default', lang }: Props) {
  const [opened, setOpened] = useState<AccountId | undefined>(
    state === 'sheet' ? 'discord' : undefined,
  );
  const [toasts] = useState(createToasts);
  return (
    <PhoneFrame
      platform={platform}
      tab="profile"
      {...(lang && { lang })}
      overlay={<Overlays opened={opened} toasts={toasts} onClose={() => setOpened(undefined)} />}
    >
      <ServicesContent state={state} onOpen={setOpened} />
    </PhoneFrame>
  );
}

function Overlays({
  opened,
  toasts,
  onClose,
}: {
  opened: AccountId | undefined;
  toasts: Toasts;
  onClose: () => void;
}) {
  const t = useCopy(copy);
  return (
    <>
      {opened !== undefined && <AccountSheet id={opened} toasts={toasts} onClose={onClose} />}
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function ServicesContent({
  state,
  onOpen,
}: {
  state: NonNullable<Props['state']>;
  onOpen: (id: AccountId) => void;
}) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const isTwitchConnected = useTwitchConnected();
  useEffect(() => {
    if (state === 'connected') setTwitchConnected(true);
    if (state === 'refused') setTwitchConnected(false);
  }, [state]);
  return (
    <PhoneScroll style={{ gap: 16 }}>
      <AppBar onBack={() => go('profile')} backLabel={t.back} />
      <ScreenTitle size="sm">{t.title}</ScreenTitle>
      <Text tone="muted">{t.intro}</Text>
      <List isBare {...(!isTwitchConnected && { title: t.toReconnect })}>
        <TwitchCard key="twitch" isRefusedFirst={state === 'refused'} />
      </List>
      <List title={t.connectedList} label={t.connectedList}>
        {accountIds.map((id) => (
          <ListRow
            key={id}
            leading={<AccountDrop id={id} />}
            title={accounts[id].name}
            subtitle={`${accounts[id].account[lang]} · ${t.count(accounts[id].areas.length)}`}
            onPress={() => onOpen(id)}
          />
        ))}
      </List>
      <ListRow
        leading={<ServiceDrop mark="" icon={Plus} size="sm" />}
        title={t.other}
        subtitle={t.inStore}
        onPress={() => go('store', 'services')}
      />
    </PhoneScroll>
  );
}

const meta = {
  title: 'Mobile/Screens/Services',
  component: ServicesPhone,
  parameters: screenParameters,
} satisfies Meta<typeof ServicesPhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const SheetIos: Story = { args: { platform: 'ios', state: 'sheet' } };
export const SheetAndroid: Story = { args: { platform: 'android', state: 'sheet' } };
export const ConnectedIos: Story = { args: { platform: 'ios', state: 'connected' } };
export const ConnectedAndroid: Story = { args: { platform: 'android', state: 'connected' } };
export const RefusedIos: Story = { args: { platform: 'ios', state: 'refused' } };
export const RefusedAndroid: Story = { args: { platform: 'android', state: 'refused' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

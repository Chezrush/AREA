import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, Monitor, Sparkles } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { View } from 'react-native';
import { Button } from '../components/Button';
import { FlowChain } from '../components/FlowChain';
import { Icon } from '../components/Icon';
import { List, ListRow } from '../components/ListRow';
import type { Provider } from '../components/ProviderLogo';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { StoreCard } from '../components/StoreCard';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import type { Tone } from '../theme';
import { chain } from './area-sample';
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
  accountIds,
  accounts,
  setTwitchConnected,
  useTwitchConnected,
} from './services-sample';
import { TwitchCard } from './twitch-card';

const copy = {
  fr: {
    title: 'Pioche',
    sections: 'Rubriques du Store',
    templates: 'Modèles',
    services: 'Services',
    count: 'Store officiel · 42 modèles',
    featured: 'À la une',
    live: 'Ne rate plus un live',
    liveServices: 'Twitch et Discord',
    liveSummary: 'Twitch, puis Discord',
    see: 'Voir le modèle',
    tell: 'Préviens tout le monde',
    tellServices: 'GitHub et Discord',
    share: 'Partage ton son',
    shareServices: 'Spotify et Discord',
    mail: 'Un mail, une tâche',
    mailServices: 'Gmail et Microsoft To Do',
    block: 'Bloque l’heure',
    blockServices: 'GitHub et Google Calendar',
    install: 'Un modèle s’installe sur le web : tu y choisis tes comptes et ses réglages.',
    connect:
      'On connecte un compte, on n’installe jamais rien. La connexion s’ouvre dans ton navigateur.',
    toReconnect: 'À reconnecter',
    connectedList: 'Connectés',
    connected: 'Connecté',
    noAccount: 'Sans compte',
    webhook: 'Aucun compte à relier. Se règle sur le web.',
  },
  en: {
    title: 'Draw',
    sections: 'Sections of the Store',
    templates: 'Templates',
    services: 'Services',
    count: 'Official Store · 42 templates',
    featured: 'Featured',
    live: 'Never miss a stream',
    liveServices: 'Twitch and Discord',
    liveSummary: 'Twitch, then Discord',
    see: 'See the template',
    tell: 'Tell everyone',
    tellServices: 'GitHub and Discord',
    share: 'Share your sound',
    shareServices: 'Spotify and Discord',
    mail: 'One email, one task',
    mailServices: 'Gmail and Microsoft To Do',
    block: 'Book the hour',
    blockServices: 'GitHub and Google Calendar',
    install: 'A template is installed on the web: you choose your accounts and its settings there.',
    connect: 'You connect an account, you never install anything. It opens in your browser.',
    toReconnect: 'To reconnect',
    connectedList: 'Connected',
    connected: 'Connected',
    noAccount: 'No account needed',
    webhook: 'No account to link. Set up on the web.',
  },
} as const;

type Section = 'templates' | 'services';

interface Props {
  platform: PhonePlatform;
  state?: 'templates' | 'services' | 'connected' | 'refused';
  lang?: Lang;
}

interface Tile {
  id: 'tell' | 'share' | 'mail' | 'block';
  color: Exclude<Tone, 'off'>;
  drops: readonly { mark: string; provider: Provider }[];
}

const tiles: readonly Tile[] = [
  {
    id: 'tell',
    color: 'mandarine',
    drops: [
      { mark: 'Gh', provider: 'github' },
      { mark: 'Di', provider: 'discord' },
    ],
  },
  {
    id: 'share',
    color: 'litchi',
    drops: [
      { mark: 'Sp', provider: 'spotify' },
      { mark: 'Di', provider: 'discord' },
    ],
  },
  {
    id: 'mail',
    color: 'pistache',
    drops: [
      { mark: 'Gm', provider: 'gmail' },
      { mark: 'Td', provider: 'microsoft' },
    ],
  },
  {
    id: 'block',
    color: 'orgeat',
    drops: [
      { mark: 'Gh', provider: 'github' },
      { mark: 'Gc', provider: 'google' },
    ],
  },
];

function Templates() {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const open = () => go('template');
  return (
    <View style={{ gap: 8 }}>
      <Text variant="label" tone="muted">
        {t.count}
      </Text>
      <StoreCard
        color="curacao"
        title={t.live}
        subtitle={t.liveServices}
        badge={{ label: t.featured, icon: Sparkles }}
        illustration={
          <FlowChain size="card" steps={chain(['tw', 'di'], lang)} summary={t.liveSummary} />
        }
        action={<Button label={t.see} variant="cassis" size="sm" onPress={open} />}
      />
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {tiles.map((tile, index) => (
          <View key={tile.id} style={{ flexGrow: 1, flexBasis: '45%' }}>
            <StoreCard
              index={index + 1}
              color={tile.color}
              title={t[tile.id]}
              subtitle={t[`${tile.id}Services`]}
              onPress={open}
              illustration={
                <View style={{ flexDirection: 'row', marginVertical: 10 }}>
                  {tile.drops.map((drop, i) => (
                    <View key={drop.mark} style={{ marginLeft: i === 0 ? 0 : -6 }}>
                      <ServiceDrop mark={drop.mark} provider={drop.provider} />
                    </View>
                  ))}
                </View>
              }
            />
          </View>
        ))}
      </View>
      <View style={{ flexDirection: 'row', gap: 12, paddingHorizontal: 6, paddingTop: 8 }}>
        <Icon icon={Monitor} size="sm" />
        <View style={{ flex: 1 }}>
          <Text variant="label">{t.install}</Text>
        </View>
      </View>
    </View>
  );
}

function Accounts({ isRefusedFirst }: { isRefusedFirst: boolean }) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const isTwitchConnected = useTwitchConnected();
  return (
    <View style={{ gap: 16 }}>
      <Text variant="strong">{t.connect}</Text>
      <List isBare {...(!isTwitchConnected && { title: t.toReconnect })}>
        <TwitchCard key="twitch" isRefusedFirst={isRefusedFirst} />
      </List>
      <List title={t.connectedList} label={t.connectedList}>
        {accountIds.map((id) => (
          <ListRow
            key={id}
            leading={<AccountDrop id={id} />}
            title={accounts[id].name}
            subtitle={`${accounts[id].account[lang]} · ${accounts[id].uses[lang]}`}
            trailing={<StatusBadge kind="ok" icon={CircleCheck} label={t.connected} isBare />}
          />
        ))}
      </List>
      <List title={t.noAccount} label={t.noAccount}>
        <ListRow
          key="webhook"
          leading={<ServiceDrop mark="Wh" color="orgeat" size="sm" />}
          title="Webhook"
          subtitle={t.webhook}
        />
      </List>
    </View>
  );
}

function StoreContent({ state = 'templates' }: Pick<Props, 'state'>) {
  const t = useCopy(copy);
  const [section, setSection] = useState<Section>(state === 'templates' ? 'templates' : 'services');
  useEffect(() => {
    if (state === 'connected') setTwitchConnected(true);
    if (state === 'refused') setTwitchConnected(false);
  }, [state]);
  return (
    <PhoneScroll style={{ gap: 14 }}>
      <View style={{ paddingTop: 40 }}>
        <ScreenTitle size="lg">{t.title}</ScreenTitle>
      </View>
      <Tabs
        label={t.sections}
        variant="accent"
        selected={section}
        onChange={(id) => setSection(id as Section)}
        items={[
          { id: 'templates', label: t.templates },
          { id: 'services', label: t.services },
        ]}
      />
      {section === 'templates' ? <Templates /> : <Accounts isRefusedFirst={state === 'refused'} />}
    </PhoneScroll>
  );
}

function StorePhone({ platform, state, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="store" {...(lang && { lang })}>
      <StoreContent {...(state && { state })} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Store',
  component: StorePhone,
  parameters: screenParameters,
} satisfies Meta<typeof StorePhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const ServicesIos: Story = { args: { platform: 'ios', state: 'services' } };
export const ServicesAndroid: Story = { args: { platform: 'android', state: 'services' } };
export const ConnectedIos: Story = { args: { platform: 'ios', state: 'connected' } };
export const ConnectedAndroid: Story = { args: { platform: 'android', state: 'connected' } };
export const RefusedIos: Story = { args: { platform: 'ios', state: 'refused' } };
export const RefusedAndroid: Story = { args: { platform: 'android', state: 'refused' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

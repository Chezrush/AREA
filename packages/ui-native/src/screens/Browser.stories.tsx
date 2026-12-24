import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { CircleCheck, Unplug } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { Button } from '../components/Button';
import { Card } from '../components/Card';
import { Chip } from '../components/Chip';
import { Heading } from '../components/Heading';
import { List, ListRow } from '../components/ListRow';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { StatusBadge } from '../components/StatusBadge';
import { Tabs } from '../components/Tabs';
import { Text } from '../components/Text';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
} from './frame';
import { SystemBrowser, SystemPrompt } from './system';

const copy = {
  fr: {
    name: 'Twitch',
    title: 'Pioche',
    sections: 'Rubriques du Store',
    templates: 'Modèles',
    services: 'Services',
    intro:
      'On connecte un compte, on n’installe jamais rien. La connexion s’ouvre dans ton navigateur.',
    reconnect: 'Reconnecter Twitch',
    toReconnect: 'À reconnecter',
    lost: 'Twitch a retiré l’accès le 14 décembre. « Live Twitch » attend.',
    connected: 'Connecté',
    connectedTitle: 'Connectés',
    back: 'Twitch est reconnecté.',
    github: 'lea-martin · Dépôts, releases, issues',
    discord: 'Léa · serveur Studio · Messages dans tes salons',
    google: 'lea@example.com · Gmail et Agenda',
    microsoft: 'lea@example.com · To Do',
    spotify: 'lea.m · Ce que tu écoutes',
    twitch: 'lea_live · Tes lives',
    without: 'Sans compte',
    webhook: 'Aucun compte à relier. Se règle sur le web.',
  },
  en: {
    name: 'Twitch',
    title: 'Pick',
    sections: 'Sections of the Store',
    templates: 'Templates',
    services: 'Services',
    intro: 'You connect an account, you never install anything. It opens in your browser.',
    reconnect: 'Reconnect Twitch',
    toReconnect: 'To reconnect',
    lost: 'Twitch withdrew the access on 14 December. “Live Twitch” is waiting.',
    connected: 'Connected',
    connectedTitle: 'Connected',
    back: 'Twitch is reconnected.',
    github: 'lea-martin · Repositories, releases, issues',
    discord: 'Léa · Studio server · Messages in your channels',
    google: 'lea@example.com · Gmail and Calendar',
    microsoft: 'lea@example.com · To Do',
    spotify: 'lea.m · What you listen to',
    twitch: 'lea_live · Your streams',
    without: 'Without account',
    webhook: 'No account to link. Set on the web.',
  },
};

const accounts = [
  { id: 'github', mark: 'Gh', name: 'GitHub' },
  { id: 'discord', mark: 'Di', name: 'Discord' },
  { id: 'google', mark: 'Go', name: 'Google' },
  { id: 'microsoft', mark: 'Ms', name: 'Microsoft' },
  { id: 'spotify', mark: 'Sp', name: 'Spotify' },
] as const;

export type Step = 'list' | 'prompt' | 'page';

/** Reconnecting a service from the Store: the sign-in happens in the browser of the system. */
export function BrowserScreen({
  platform,
  lang,
  start = 'list',
}: {
  platform: PhonePlatform;
  lang?: Lang;
  start?: Step;
}) {
  const [step, setStep] = useState<Step>(start);
  const [isConnected, setConnected] = useState(false);
  const close = () => setStep('list');
  const overlay =
    step === 'prompt' ? (
      <SystemPrompt host="area.example.com" onCancel={close} onContinue={() => setStep('page')} />
    ) : step === 'page' ? (
      <SystemBrowser
        platform={platform}
        provider="Twitch"
        host="id.twitch.tv"
        account="lea_live"
        onClose={close}
        onAllow={() => {
          setConnected(true);
          close();
        }}
      />
    ) : undefined;
  return (
    <PhoneFrame platform={platform} tab="store" {...(lang && { lang })} overlay={overlay}>
      <Services
        isConnected={isConnected}
        onReconnect={() => setStep(platform === 'ios' ? 'prompt' : 'page')}
      />
    </PhoneFrame>
  );
}

function Services({ isConnected, onReconnect }: { isConnected: boolean; onReconnect: () => void }) {
  const words = useCopy(copy);
  const go = useGo();
  const connected = <Chip variant="bare" icon={CircleCheck} label={words.connected} />;
  return (
    <PhoneScroll style={{ gap: 14 }}>
      <View style={{ paddingTop: 24 }}>
        <ScreenTitle size="lg">{words.title}</ScreenTitle>
      </View>
      <Tabs
        label={words.sections}
        variant="accent"
        selected="services"
        onChange={() => go('store')}
        items={[
          { id: 'templates', label: words.templates },
          { id: 'services', label: words.services },
        ]}
      />
      <Text variant="strong">{words.intro}</Text>
      {isConnected ? (
        <StatusBadge kind="live" icon={CircleCheck} label={words.back} />
      ) : (
        <Card variant="grenadine">
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 14 }}>
            <ServiceDrop mark="Tw" provider="twitch" size="lg" />
            <View style={{ flex: 1 }}>
              <Heading level={2} size="card">
                {words.name}
              </Heading>
              <Text variant="strong">lea_live</Text>
            </View>
            <Chip label={words.toReconnect} icon={Unplug} />
          </View>
          <Text variant="strong">{words.lost}</Text>
          <Button label={words.reconnect} variant="cassis" isFullWidth onPress={onReconnect} />
        </Card>
      )}
      <List title={words.connectedTitle}>
        {isConnected && (
          <ListRow
            key="twitch"
            title="Twitch"
            subtitle={words.twitch}
            leading={<ServiceDrop mark="Tw" provider="twitch" />}
            trailing={connected}
          />
        )}
        {accounts.map(({ id, mark, name }) => (
          <ListRow
            key={id}
            title={name}
            subtitle={words[id]}
            leading={<ServiceDrop mark={mark} provider={id} />}
            trailing={connected}
          />
        ))}
      </List>
      <List title={words.without}>
        <ListRow
          key="webhook"
          title="Webhook"
          subtitle={words.webhook}
          leading={<ServiceDrop mark="Wh" color="orgeat" />}
        />
      </List>
    </PhoneScroll>
  );
}

const meta = {
  title: 'Mobile/Screens/Browser',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <BrowserScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <BrowserScreen platform="android" /> };
export const PromptIos: StoryObj = {
  render: () => <BrowserScreen platform="ios" start="prompt" />,
};
export const PageIos: StoryObj = { render: () => <BrowserScreen platform="ios" start="page" /> };
export const PageAndroid: StoryObj = {
  render: () => <BrowserScreen platform="android" start="page" />,
};
export const EnglishIos: StoryObj = { render: () => <BrowserScreen platform="ios" lang="en" /> };

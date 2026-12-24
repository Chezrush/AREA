import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import {
  BadgeCheck,
  CircleCheck,
  Copy,
  ExternalLink,
  Hash,
  MessageSquare,
  Unplug,
} from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { FlowChain } from '../components/FlowChain';
import { Heading } from '../components/Heading';
import { HeroPanel } from '../components/HeroPanel';
import { Icon } from '../components/Icon';
import { Link } from '../components/Link';
import { List } from '../components/ListRow';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceRow } from '../components/ServiceRow';
import { StatusBadge } from '../components/StatusBadge';
import { StepList } from '../components/StepList';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts } from '../components/toasts';
import { chain, Mark } from './area-sample';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  phones,
  screenParameters,
  useCopy,
  useGo,
  useLang,
  usePlatform,
} from './frame';

const copy = {
  fr: {
    back: 'Retour au Store',
    official: 'Store officiel',
    name: 'Ne rate plus un live',
    description:
      'Dès que tu lances un live sur Twitch, un message part dans le salon Discord de ton choix.',
    summary: 'Twitch, puis Discord',
    install: 'Installer sur le web',
    installNote:
      'Le modèle s’ouvre sur le web, prêt à installer : tu y choisis tes comptes et ses réglages.',
    opening: 'Ouverture du modèle dans le navigateur.',
    copy: 'Copier le lien',
    copied: 'Lien copié.',
    services: 'Services nécessaires',
    discordAccount: 'Léa · serveur Studio',
    broken: 'À reconnecter',
    connected: 'Connecté',
    warning: 'Twitch est à reconnecter : tu peux le faire d’ici, avant d’installer. ',
    reconnect: 'Reconnecter',
    reconnected: 'Twitch est reconnecté.',
    what: 'Ce qu’il fait',
    steps: 'Étapes du modèle',
    live: 'Un live commence',
    message: 'Message dans le salon choisi',
    settings: 'Tu régleras',
    channel: 'Le salon Discord',
    text: 'Le texte du message (proposé : « Je suis en live : titre du live »)',
    toasts: 'Messages',
    close: 'Fermer',
  },
  en: {
    back: 'Back to the Store',
    official: 'Official store',
    name: 'Never miss a live',
    description: 'When you go live on Twitch, a message goes to the Discord channel you choose.',
    summary: 'Twitch, then Discord',
    install: 'Install on the web',
    installNote:
      'The template opens on the web, ready to install: you pick your accounts and its settings there.',
    opening: 'Opening the template in the browser.',
    copy: 'Copy the link',
    copied: 'Link copied.',
    services: 'Services needed',
    discordAccount: 'Léa · Studio server',
    broken: 'Reconnect',
    connected: 'Connected',
    warning: 'Twitch needs to be reconnected: you can do it here, before installing. ',
    reconnect: 'Reconnect now',
    reconnected: 'Twitch is connected again.',
    what: 'What it does',
    steps: 'Steps of the template',
    live: 'A stream starts',
    message: 'Message in the chosen channel',
    settings: 'You will set',
    channel: 'The Discord channel',
    text: 'The text of the message (suggested: “I am live: title of the stream”)',
    toasts: 'Messages',
    close: 'Close',
  },
} as const;

interface Props {
  platform: PhonePlatform;
  lang?: Lang;
}

function TemplateContent() {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const platform = usePlatform();
  const [toasts] = useState(createToasts);
  const [isConnected, setConnected] = useState(false);
  const reconnect = () => {
    setConnected(true);
    toasts.show({ kind: 'success', message: t.reconnected });
  };
  return (
    <>
      <HeroPanel
        color="curacao"
        topInset={phones[platform].top}
        bottomInset={platform === 'ios' ? 128 : 132}
        header={
          <>
            <AppBar
              onBack={() => go('store')}
              backLabel={t.back}
              center={<StatusBadge kind="ink" icon={BadgeCheck} label={t.official} />}
            />
            <ScreenTitle size="sm">{t.name}</ScreenTitle>
            <Text variant="strong">{t.description}</Text>
            <View style={{ alignItems: 'center' }}>
              <FlowChain
                steps={chain(['tw', 'di'], lang)}
                summary={t.summary}
                isDisconnected={!isConnected}
              />
            </View>
          </>
        }
      >
        <Button
          label={t.install}
          icon={ExternalLink}
          isFullWidth
          onPress={() => toasts.show({ message: t.opening })}
        />
        <Text variant="label" tone="muted" isCentered>
          {t.installNote}
        </Text>
        <Button
          label={t.copy}
          icon={Copy}
          variant="soft"
          size="sm"
          isFullWidth
          onPress={() => toasts.show({ kind: 'success', message: t.copied })}
        />
        <View style={{ marginTop: 14 }}>
          <Heading level={2}>{t.services}</Heading>
        </View>
        <List label={t.services}>
          <ServiceRow
            key="twitch"
            mark={<Mark id="tw" size="md" />}
            name="Twitch"
            detail="lea_live"
            trailing={
              isConnected ? (
                <StatusBadge kind="ok" icon={CircleCheck} label={t.connected} />
              ) : (
                <StatusBadge kind="bad" icon={Unplug} label={t.broken} />
              )
            }
          />
          <ServiceRow
            key="discord"
            mark={<Mark id="di" size="md" />}
            name="Discord"
            detail={t.discordAccount}
            trailing={<StatusBadge kind="ok" icon={CircleCheck} label={t.connected} />}
          />
        </List>
        {!isConnected && (
          <View style={{ gap: 4 }}>
            <Text variant="label" tone="muted">
              {t.warning}
            </Text>
            <Link href="#reconnect" onPress={reconnect}>
              {t.reconnect}
            </Link>
          </View>
        )}
        <View style={{ marginTop: 14 }}>
          <Heading level={2}>{t.what}</Heading>
        </View>
        <StepList
          label={t.steps}
          steps={[
            { id: 'live', title: t.live, subtitle: 'Twitch', mark: <Mark id="tw" /> },
            { id: 'message', title: t.message, subtitle: 'Discord', mark: <Mark id="di" /> },
          ]}
        />
        <View style={{ marginTop: 14 }}>
          <Heading level={2}>{t.settings}</Heading>
        </View>
        <View style={{ gap: 8, paddingLeft: 4 }}>
          {[
            { icon: Hash, label: t.channel },
            { icon: MessageSquare, label: t.text },
          ].map((row) => (
            <View key={row.label} accessible style={{ flexDirection: 'row', gap: 10 }}>
              <Icon icon={row.icon} size="sm" />
              <View style={{ flex: 1 }}>
                <Text variant="strong">{row.label}</Text>
              </View>
            </View>
          ))}
        </View>
      </HeroPanel>
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function TemplateScreen({ platform, lang }: Props) {
  return (
    <PhoneFrame platform={platform} tab="store" barColor="#25060F" {...(lang && { lang })}>
      <TemplateContent />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Template',
  component: TemplateScreen,
  parameters: screenParameters,
} satisfies Meta<typeof TemplateScreen>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

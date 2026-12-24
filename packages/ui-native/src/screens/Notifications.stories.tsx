import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { Bell, CircleCheck, CirclePause, LoaderCircle } from 'lucide-react-native';
import { useState } from 'react';
import { Text as NativeText, Pressable, View } from 'react-native';
import { AreaCard, AreaStack } from '../components/AreaCard';
import { Button } from '../components/Button';
import { FlowChain } from '../components/FlowChain';
import { Logo } from '../components/Logo';
import { NotificationPreview } from '../components/NotificationPreview';
import { Overlay } from '../components/Overlay';
import { ScreenTitle } from '../components/ScreenTitle';
import { Sheet } from '../components/Sheet';
import { StatusBadge } from '../components/StatusBadge';
import { Switch } from '../components/Switch';
import { Text } from '../components/Text';
import { ToastRegion } from '../components/Toast';
import { createToasts, type Toasts } from '../components/toasts';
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
  usePlatform,
} from './frame';

const copy = {
  fr: {
    allGood: 'Tout roule',
    list: 'Mes AREA',
    enable: (name: string) => `Activer ${name}`,
    running: 'En cours',
    active: 'Actif',
    paused: 'En pause',
    sheet: 'On te prévient ?',
    close: 'Fermer',
    app: 'AREA',
    now: 'maintenant',
    failed: 'Live Twitch a échoué',
    failedBody: 'Twitch demande une nouvelle autorisation. Touche pour reconnecter.',
    lead: 'Une notification seulement quand un AREA échoue ou qu’une revue attend ta réponse. Jamais de pub, jamais de récap.',
    later: 'Tu choisis ce qui te prévient dans Profil, Notifications.',
    enableNotifications: 'Activer les notifications',
    notNow: 'Plus tard',
    ask: 'Me le demander',
    system: {
      title: '« AREA » souhaite vous envoyer des notifications',
      body: 'Les notifications peuvent inclure des alertes, des sons et des pastilles d’icônes. Vous pouvez les configurer dans Réglages.',
      androidTitle: 'Autoriser AREA à vous envoyer des notifications ?',
      allow: 'Autoriser',
      deny: 'Ne pas autoriser',
    },
    granted: 'Notifications activées.',
    denied: 'Pas de notifications. Tu pourras les activer dans les réglages.',
    toasts: 'Messages',
  },
  en: {
    allGood: 'All good',
    list: 'My AREAs',
    enable: (name: string) => `Turn on ${name}`,
    running: 'Running',
    active: 'Active',
    paused: 'Paused',
    sheet: 'Shall we tell you?',
    close: 'Close',
    app: 'AREA',
    now: 'now',
    failed: 'Twitch live failed',
    failedBody: 'Twitch asks for a new authorisation. Touch to reconnect.',
    lead: 'A notification only when an AREA fails or a review waits for your answer. No advertising, no digest.',
    later: 'You choose what tells you in Profile, Notifications.',
    enableNotifications: 'Turn notifications on',
    notNow: 'Later',
    ask: 'Ask me',
    system: {
      title: '“AREA” would like to send you notifications',
      body: 'Notifications may include alerts, sounds and icon badges. You can configure them in Settings.',
      androidTitle: 'Allow AREA to send you notifications?',
      allow: 'Allow',
      deny: 'Don’t allow',
    },
    granted: 'Notifications are on.',
    denied: 'No notifications. You can turn them on in the settings.',
    toasts: 'Messages',
  },
} as const;

type Step = 'ask' | 'system' | 'closed';

interface Props {
  platform: PhonePlatform;
  state?: 'ask' | 'system';
  lang?: Lang;
}

/**
 * The permission prompt that iOS and Android draw themselves. It is not a component of the
 * library: the application only asks the system, this stands in for it in the preview.
 */
function SystemPrompt({ onAnswer }: { onAnswer: (isAllowed: boolean) => void }) {
  const t = useCopy(copy).system;
  const isIos = usePlatform() === 'ios';
  const title = isIos ? t.title : t.androidTitle;
  const choices = isIos
    ? [
        { label: t.deny, isAllowed: false },
        { label: t.allow, isAllowed: true },
      ]
    : [
        { label: t.allow, isAllowed: true },
        { label: t.deny, isAllowed: false },
      ];
  return (
    <Overlay isOpen onDismiss={() => {}} isDismissable={false} placement="center">
      <View
        role="alertdialog"
        accessibilityLabel={title}
        style={{
          alignSelf: 'center',
          width: isIos ? 314 : 364,
          padding: isIos ? 18 : 24,
          gap: 12,
          borderRadius: isIos ? 34 : 28,
          backgroundColor: isIos ? '#F2F2F7' : '#F3EDF7',
        }}
      >
        {!isIos && (
          <View style={{ alignSelf: 'center' }}>
            <Bell size={24} color="#49454F" />
          </View>
        )}
        <NativeText
          accessibilityRole="header"
          style={{
            textAlign: 'center',
            color: '#1C1B1F',
            fontSize: isIos ? 17 : 24,
            fontWeight: isIos ? '700' : '400',
          }}
        >
          {title}
        </NativeText>
        {isIos && (
          <NativeText style={{ textAlign: 'center', color: '#1C1B1F', fontSize: 14 }}>
            {t.body}
          </NativeText>
        )}
        <View style={{ flexDirection: isIos ? 'row' : 'column', gap: 8 }}>
          {choices.map(({ label, isAllowed }) => (
            <Pressable
              key={label}
              accessibilityRole="button"
              accessibilityLabel={label}
              onPress={() => onAnswer(isAllowed)}
              style={({ pressed }) => ({
                ...(isIos && { flex: 1 }),
                minHeight: 48,
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: 99,
                opacity: pressed ? 0.7 : 1,
                backgroundColor: isIos ? '#E4E4EA' : isAllowed ? '#65519F' : '#E8DEF8',
              })}
            >
              <NativeText
                style={{
                  fontSize: isIos ? 17 : 14,
                  fontWeight: '600',
                  color: isIos ? '#0055D4' : isAllowed ? '#FFFFFF' : '#1D192B',
                }}
              >
                {label}
              </NativeText>
            </Pressable>
          ))}
        </View>
      </View>
    </Overlay>
  );
}

function Overlays({
  step,
  toasts,
  onStep,
}: {
  step: Step;
  toasts: Toasts;
  onStep: (step: Step) => void;
}) {
  const t = useCopy(copy);
  return (
    <>
      <Sheet
        isOpen={step !== 'closed'}
        onOpenChange={() => onStep('closed')}
        title={t.sheet}
        closeLabel={t.close}
        preview={
          <NotificationPreview
            icon={<Logo variant="app" />}
            app={t.app}
            time={t.now}
            title={t.failed}
            body={t.failedBody}
          />
        }
      >
        <Text variant="strong">{t.lead}</Text>
        <Text variant="label" tone="muted">
          {t.later}
        </Text>
        <Button
          label={t.enableNotifications}
          icon={Bell}
          isFullWidth
          onPress={() => onStep('system')}
        />
        <Button label={t.notNow} variant="soft" isFullWidth onPress={() => onStep('closed')} />
      </Sheet>
      {step === 'system' && (
        <SystemPrompt
          onAnswer={(isAllowed) => {
            onStep('closed');
            toasts.show(
              isAllowed ? { kind: 'success', message: t.granted } : { message: t.denied },
            );
          }}
        />
      )}
      <ToastRegion toasts={toasts} label={t.toasts} closeLabel={t.close} />
    </>
  );
}

function Areas({ isClosed, onAsk }: { isClosed: boolean; onAsk: () => void }) {
  const t = useCopy(copy);
  const [lang] = useLang();
  const go = useGo();
  const { paused, setActive, open } = useSession();
  const ids: readonly AreaId[] = ['release', 'issues', 'twitch', 'artist'];
  return (
    <PhoneScroll style={{ gap: 20 }}>
      <ScreenTitle size="xl">{t.allGood}</ScreenTitle>
      {isClosed && <Button label={t.ask} icon={Bell} variant="soft" onPress={onAsk} />}
      <AreaStack label={t.list}>
        {ids.map((id) => {
          const area = areas[lang][id];
          const isPaused = paused[id];
          const badge = isPaused
            ? ({ kind: 'neutral', icon: CirclePause, label: t.paused } as const)
            : id === 'release'
              ? ({ kind: 'live', icon: LoaderCircle, label: t.running } as const)
              : ({ kind: 'ok', icon: CircleCheck, label: t.active } as const);
          return (
            <AreaCard
              key={id}
              name={area.name}
              tone={tones[id]}
              isPaused={isPaused}
              onPress={() => {
                open(id);
                go('areadetail');
              }}
              chain={
                id === 'release' && !isPaused ? (
                  <FlowChain
                    steps={chain(
                      area.steps.map((step) => step.id),
                      lang,
                    )}
                    summary={area.summary}
                    activeIndex={3}
                  />
                ) : null
              }
              status={<StatusBadge {...badge} />}
              meta={area.meta}
              actions={
                <Switch
                  label={t.enable(area.name)}
                  isSelected={!isPaused}
                  onChange={(isActive) => setActive(id, isActive)}
                />
              }
            />
          );
        })}
      </AreaStack>
    </PhoneScroll>
  );
}

function NotificationsPhone({ platform, state = 'ask', lang }: Props) {
  const [step, setStep] = useState<Step>(state);
  const [toasts] = useState(createToasts);
  return (
    <PhoneFrame
      platform={platform}
      tab="home"
      {...(lang && { lang })}
      overlay={<Overlays step={step} toasts={toasts} onStep={setStep} />}
    >
      <Areas isClosed={step === 'closed'} onAsk={() => setStep('ask')} />
    </PhoneFrame>
  );
}

const meta = {
  title: 'Mobile/Screens/Notifications',
  component: NotificationsPhone,
  parameters: screenParameters,
} satisfies Meta<typeof NotificationsPhone>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Ios: Story = { args: { platform: 'ios' } };
export const Android: Story = { args: { platform: 'android' } };
export const SystemIos: Story = { args: { platform: 'ios', state: 'system' } };
export const SystemAndroid: Story = { args: { platform: 'android', state: 'system' } };
export const EnglishIos: Story = { args: { platform: 'ios', lang: 'en' } };
export const EnglishAndroid: Story = { args: { platform: 'android', lang: 'en' } };

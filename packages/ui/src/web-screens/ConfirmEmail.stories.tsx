import type { Meta, StoryObj } from '@storybook/react-vite';
import { Check, Mail, WifiOff } from 'lucide-react';
import { useState } from 'react';
import { Button } from '../components/Button';
import { Divider } from '../components/Divider';
import { FormMessage } from '../components/FormMessage';
import { Heading } from '../components/Heading';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { ServiceDrop } from '../components/ServiceDrop';
import { Text } from '../components/Text';
import { AuthPage, type AuthScreenProps, clock, rememberedEmail, useCountdown } from './auth-kit';
import { atWidth, useWebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    waiting: {
      title: 'Presque fini',
      tagline: 'Plus qu’une étape',
      heading: 'Confirme ton adresse e-mail',
    },
    done: { title: 'Bienvenue', tagline: 'C’est parti', heading: 'Adresse confirmée' },
    sent: 'On a envoyé un lien à',
    open: 'Ouvre-le pour activer ton compte. Il reste valable 24 heures.',
    nothing: 'Rien reçu ? Regarde dans les courriers indésirables, ou demande un nouveau lien.',
    resend: 'Renvoyer le lien',
    wait: (left: string) => `Tu pourras le redemander dans ${left}.`,
    ready: 'Tu peux le redemander.',
    resent: 'Un nouveau lien vient de partir.',
    change: 'Changer d’adresse',
    opened: 'J’ai ouvert le lien',
    yours: 'est bien à toi. Ton compte est prêt.',
    start: 'Pour commencer, relie un premier service ou pars d’un modèle du Store.',
    model: 'Choisir un modèle',
    first: 'Créer mon premier AREA',
    expired: 'Ce lien a expiré. Demande un nouveau lien.',
    offline: 'Tu es hors ligne',
    offlineBody: 'Le lien pourra être renvoyé dès que le réseau revient.',
  },
  en: {
    waiting: {
      title: 'Almost done',
      tagline: 'One more step',
      heading: 'Confirm your email address',
    },
    done: { title: 'Welcome', tagline: 'Here we go', heading: 'Address confirmed' },
    sent: 'We sent a link to',
    open: 'Open it to activate your account. It stays valid for 24 hours.',
    nothing: 'Nothing received? Look in your spam folder, or ask for a new link.',
    resend: 'Send the link again',
    wait: (left: string) => `You can ask again in ${left}.`,
    ready: 'You can ask again.',
    resent: 'A new link is on its way.',
    change: 'Change the address',
    opened: 'I opened the link',
    yours: 'is yours. Your account is ready.',
    start: 'To begin, link a first service or start from a Store template.',
    model: 'Choose a template',
    first: 'Create my first AREA',
    expired: 'This link has expired. Ask for a new one.',
    offline: 'You are offline',
    offlineBody: 'The link can be sent again as soon as the network is back.',
  },
};

interface Props extends AuthScreenProps {
  isConfirmed?: boolean;
  isExpired?: boolean;
  isOffline?: boolean;
  /** Seconds before the link can be asked again. */
  wait?: number;
}

function ConfirmEmail({
  forcedLang,
  onNavigate,
  isConfirmed = false,
  isExpired,
  isOffline,
  wait = 42,
}: Props) {
  const [lang, setLang] = useWebLang(forcedLang);
  const t = words[lang];
  const [isDone, setDone] = useState(isConfirmed);
  const [isResent, setResent] = useState(false);
  const [left, setLeft] = useCountdown(wait);
  const email = rememberedEmail();
  const page = isDone ? t.done : t.waiting;

  return (
    <AuthPage
      lang={lang}
      onLangChange={setLang}
      onNavigate={onNavigate}
      title={page.title}
      tagline={page.tagline}
      reached={isDone ? 3 : 1}
      cardLabel={page.heading}
    >
      <div className="flex flex-col items-start gap-[18px]">
        <ServiceDrop
          mark=""
          icon={isDone ? Check : Mail}
          color={isDone ? 'pistache' : 'curacao'}
          size="hero"
        />
        <Heading level={2} size="title">
          {page.heading}
        </Heading>
        {isDone ? (
          <>
            <Text>
              <b>{email}</b> {t.yours}
            </Text>
            <Text variant="label" tone="muted">
              {t.start}
            </Text>
            <div className="flex w-full flex-col gap-[18px]">
              <Button label={t.model} href={webHref('store')} isFullWidth />
              <Button label={t.first} href={webHref('builder')} variant="soft" isFullWidth />
            </div>
          </>
        ) : (
          <>
            {isOffline && <Notice icon={WifiOff} title={t.offline} body={t.offlineBody} />}
            {isExpired && !isResent && <FormMessage>{t.expired}</FormMessage>}
            {isResent && <FormMessage kind="success">{t.resent}</FormMessage>}
            <Text>
              {t.sent} <b>{email}</b>. {t.open}
            </Text>
            <Text variant="label" tone="muted">
              {t.nothing}
            </Text>
            <div className="flex w-full flex-col items-center gap-3">
              <Button
                label={t.resend}
                variant="soft"
                isFullWidth
                isDisabled={left > 0 || (isOffline ?? false)}
                onPress={() => {
                  setResent(true);
                  setLeft(60);
                }}
              />
              <Text variant="caption" tone="muted">
                {left > 0 ? t.wait(clock(left)) : t.ready}
              </Text>
            </div>
            <div className="w-full">
              <Divider />
            </div>
            <div className="flex w-full flex-wrap justify-between gap-x-4">
              <Link href={webHref('sign-up')}>{t.change}</Link>
              <Button label={t.opened} variant="line" size="sm" onPress={() => setDone(true)} />
            </div>
          </>
        )}
      </div>
    </AuthPage>
  );
}

const meta: Meta<typeof ConfirmEmail> = {
  title: 'Web/Screens/ConfirmEmail',
  component: ConfirmEmail,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof ConfirmEmail>;

export const Default: Story = {};
export const Confirmed: Story = { args: { isConfirmed: true } };
export const ExpiredLink: Story = { args: { isExpired: true, wait: 0 } };
export const Offline: Story = { args: { isOffline: true } };
export const English: Story = { args: { forcedLang: 'en' } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };

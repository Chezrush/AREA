import type { Meta, StoryObj } from '@storybook/react-vite';
import { WifiOff } from 'lucide-react';
import { type FormEvent, useState } from 'react';
import { Button } from '../components/Button';
import { Divider } from '../components/Divider';
import { FormMessage } from '../components/FormMessage';
import { Heading } from '../components/Heading';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { AuthPage, type AuthScreenProps, isEmail, rememberedEmail } from './auth-kit';
import { atWidth, useWebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Mot de passe oublié',
    intro:
      'Donne l’adresse de ton compte. On t’envoie un lien pour choisir un nouveau mot de passe.',
    email: 'E-mail',
    hint: 'Le lien reste valable 30 minutes.',
    badEmail: 'Entre une adresse complète, par exemple lea@example.com.',
    send: 'Envoyer le lien',
    again: 'Renvoyer le lien',
    sent: (email: string) => `Si un compte existe pour ${email}, un lien vient de partir.`,
    same: 'Par sécurité, on affiche le même message que le compte existe ou non.',
    remember: 'Tu t’en souviens ?',
    signIn: 'Se connecter',
    offline: 'Tu es hors ligne',
    offlineBody: 'Le lien pourra partir dès que le réseau revient.',
    server: 'Le serveur ne répond pas. Aucun lien n’est parti : réessaie.',
  },
  en: {
    title: 'Forgot password',
    intro: 'Give the address of your account. We send you a link to choose a new password.',
    email: 'Email',
    hint: 'The link stays valid for 30 minutes.',
    badEmail: 'Enter a full address, such as lea@example.com.',
    send: 'Send the link',
    again: 'Send the link again',
    sent: (email: string) => `If an account exists for ${email}, a link is on its way.`,
    same: 'For your safety, the message is the same whether the account exists or not.',
    remember: 'You remember it?',
    signIn: 'Sign in',
    offline: 'You are offline',
    offlineBody: 'The link can leave as soon as the network is back.',
    server: 'The server does not answer. No link was sent: try again.',
  },
};

interface Props extends AuthScreenProps {
  isSentAlready?: boolean;
  isOffline?: boolean;
  isServerDown?: boolean;
}

function ForgotPassword({ forcedLang, onNavigate, isSentAlready, isOffline, isServerDown }: Props) {
  const [lang, setLang] = useWebLang(forcedLang);
  const t = words[lang];
  const [email, setEmail] = useState(rememberedEmail);
  const [isWrong, setWrong] = useState(false);
  const [sentTo, setSentTo] = useState(isSentAlready ? rememberedEmail() : undefined);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    setWrong(!isEmail(email));
    if (isEmail(email) && !isOffline) setSentTo(email);
  };

  return (
    <AuthPage
      lang={lang}
      onLangChange={setLang}
      onNavigate={onNavigate}
      title={t.title}
      cardLabel={t.title}
    >
      <div className="flex flex-col gap-[18px]">
        <Heading level={2} size="title">
          {t.title}
        </Heading>
        <Text>{t.intro}</Text>
        {isOffline && <Notice icon={WifiOff} title={t.offline} body={t.offlineBody} />}
        {isServerDown && <FormMessage>{t.server}</FormMessage>}
        {sentTo !== undefined && <FormMessage kind="success">{t.sent(sentTo)}</FormMessage>}
        <form noValidate className="flex flex-col gap-[18px]" onSubmit={submit}>
          <TextField
            label={t.email}
            type="email"
            autoComplete="email"
            hint={t.hint}
            value={email}
            onChange={(value) => {
              setEmail(value);
              setWrong(false);
            }}
            {...(isWrong && { error: t.badEmail })}
          />
          <Button
            type="submit"
            label={sentTo === undefined ? t.send : t.again}
            isFullWidth
            isDisabled={isOffline ?? false}
          />
        </form>
        <Text variant="label" tone="muted">
          {t.same}
        </Text>
        <Divider />
        <div className="flex flex-wrap items-baseline justify-center gap-x-2">
          <Text as="span" variant="label" tone="muted">
            {t.remember}
          </Text>
          <Link href={webHref('sign-in')}>{t.signIn}</Link>
        </div>
      </div>
    </AuthPage>
  );
}

const meta: Meta<typeof ForgotPassword> = {
  title: 'Web/Screens/ForgotPassword',
  component: ForgotPassword,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof ForgotPassword>;

export const Default: Story = {};
export const Sent: Story = { args: { isSentAlready: true } };
export const Offline: Story = { args: { isOffline: true } };
export const ServerError: Story = { args: { isServerDown: true } };
export const English: Story = { args: { forcedLang: 'en' } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };

import type { Meta, StoryObj } from '@storybook/react-vite';
import { Lock } from 'lucide-react';
import { Button } from '../components/Button';
import { Heading } from '../components/Heading';
import { Notice } from '../components/Notice';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { AuthPage, type AuthScreenProps, goTo, rememberedEmail, useCountdown } from './auth-kit';
import { atWidth, useWebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Trop d’essais',
    tagline: 'On souffle un peu',
    heading: 'Connexion',
    alert: 'Trop de tentatives',
    why: '5 mots de passe faux de suite. Pour protéger ton compte, réessaie dans',
    email: 'E-mail',
    password: 'Mot de passe',
    retry: (rest: string) => `Réessayer dans ${rest}`,
    over: 'L’attente est finie : tu peux réessayer.',
    signIn: 'Se connecter',
    lost: 'Tu ne retrouves plus ton mot de passe ? Le lien de réinitialisation marche même pendant l’attente.',
    forgot: 'Mot de passe oublié',
  },
  en: {
    title: 'Too many tries',
    tagline: 'Let us breathe',
    heading: 'Sign in',
    alert: 'Too many attempts',
    why: '5 wrong passwords in a row. To protect your account, try again in',
    email: 'Email',
    password: 'Password',
    retry: (rest: string) => `Try again in ${rest}`,
    over: 'The wait is over: you can try again.',
    signIn: 'Sign in',
    lost: 'Cannot find your password? The reset link works even during the wait.',
    forgot: 'Forgot password',
  },
};

const duration = (seconds: number) =>
  `${Math.floor(seconds / 60)} min ${String(seconds % 60).padStart(2, '0')} s`;

interface Props extends AuthScreenProps {
  /** Seconds of the block. */
  wait?: number;
}

function TooManyAttempts({ forcedLang, onNavigate, wait = 271 }: Props) {
  const [lang, setLang] = useWebLang(forcedLang);
  const t = words[lang];
  const [left] = useCountdown(wait);
  const isBlocked = left > 0;

  return (
    <AuthPage
      lang={lang}
      onLangChange={setLang}
      onNavigate={onNavigate}
      title={t.title}
      tagline={t.tagline}
      isOff={isBlocked}
      cardLabel={t.heading}
    >
      <div className="flex flex-col gap-[18px]">
        <Heading level={2} size="title">
          {t.heading}
        </Heading>
        {isBlocked ? (
          <Notice
            kind="danger"
            icon={Lock}
            title={t.alert}
            body={
              <>
                {t.why} {/* The alert is read once, with the duration it started with. */}
                <b aria-hidden="true">{duration(left)}</b>
                <span className="sr-only">{duration(wait)}</span>.
              </>
            }
          />
        ) : (
          <Notice title={t.over} />
        )}
        <form
          noValidate
          className="flex flex-col gap-[18px]"
          onSubmit={(event) => {
            event.preventDefault();
            goTo(onNavigate, webHref('sign-in'));
          }}
        >
          <TextField
            label={t.email}
            type="email"
            defaultValue={rememberedEmail()}
            isDisabled={isBlocked}
          />
          <TextField label={t.password} type="password" isDisabled={isBlocked} />
          <Button
            type="submit"
            variant={isBlocked ? 'soft' : 'primary'}
            label={isBlocked ? t.retry(duration(left)) : t.signIn}
            isDisabled={isBlocked}
            isFullWidth
          />
        </form>
        <Text variant="label" tone="muted">
          {t.lost}
        </Text>
        <Button label={t.forgot} variant="soft" href="#/auth/forgot" isFullWidth />
      </div>
    </AuthPage>
  );
}

const meta: Meta<typeof TooManyAttempts> = {
  title: 'Web/Screens/TooManyAttempts',
  component: TooManyAttempts,
  ...webMeta,
};
export default meta;

type Story = StoryObj<typeof TooManyAttempts>;

export const Default: Story = {};
export const WaitOver: Story = { args: { wait: 0 } };
export const English: Story = { args: { forcedLang: 'en' } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };

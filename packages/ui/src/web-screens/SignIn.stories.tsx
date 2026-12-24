import type { Meta, StoryObj } from '@storybook/react-vite';
import { Eye, EyeOff, WifiOff } from 'lucide-react';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { AuthSeparator } from '../components/AuthLayout';
import { Button } from '../components/Button';
import { FormMessage } from '../components/FormMessage';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { ProviderButton } from '../components/ProviderButton';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import {
  AuthPage,
  type AuthScreenProps,
  goTo,
  isEmail,
  rememberEmail,
  rememberedEmail,
} from './auth-kit';
import { atWidth, useWebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Connexion',
    card: 'Se connecter',
    captions: [
      'Une release est publiée',
      'Un message part dans #annonces',
      'Un mail part aux testeurs',
      'Le déploiement est au calendrier',
      'C’est fait',
    ],
    pause: 'Mettre l’animation en pause',
    play: 'Lancer l’animation',
    google: 'Continuer avec Google',
    microsoft: 'Continuer avec Microsoft',
    or: 'ou avec ton e-mail',
    email: 'E-mail',
    password: 'Mot de passe',
    show: 'Afficher le mot de passe',
    hide: 'Masquer le mot de passe',
    forgot: 'Mot de passe oublié ?',
    submit: 'Se connecter',
    busy: 'Connexion…',
    none: 'Pas encore de compte ?',
    create: 'Créer un compte',
    badEmail: 'Entre une adresse complète, par exemple lea@example.com.',
    noPassword: 'Entre ton mot de passe.',
    wrong: 'Ce mot de passe ne correspond pas à cet e-mail. Réessaie ou réinitialise-le.',
    redirect: (provider: string) => `Redirection vers ${provider}…`,
    offline: 'Tu es hors ligne',
    offlineBody: 'La connexion reprendra dès que le réseau revient.',
    server: 'Le serveur ne répond pas. Réessaie dans un instant.',
  },
  en: {
    title: 'Sign in',
    card: 'Sign in',
    captions: [
      'A release is published',
      'A message goes to #announcements',
      'A mail leaves for the testers',
      'The deployment is in the calendar',
      'Done',
    ],
    pause: 'Pause the animation',
    play: 'Play the animation',
    google: 'Continue with Google',
    microsoft: 'Continue with Microsoft',
    or: 'or with your email',
    email: 'Email',
    password: 'Password',
    show: 'Show the password',
    hide: 'Hide the password',
    forgot: 'Forgot your password?',
    submit: 'Sign in',
    busy: 'Signing in…',
    none: 'No account yet?',
    create: 'Create an account',
    badEmail: 'Enter a full address, such as lea@example.com.',
    noPassword: 'Enter your password.',
    wrong: 'This password does not match this email. Try again or reset it.',
    redirect: (provider: string) => `Redirecting to ${provider}…`,
    offline: 'You are offline',
    offlineBody: 'Sign-in resumes as soon as the network is back.',
    server: 'The server does not answer. Try again in a moment.',
  },
};

interface Props extends AuthScreenProps {
  /** The attempt of the board: a filled password that was refused. */
  isWrong?: boolean;
  isBusy?: boolean;
  isOffline?: boolean;
  isServerDown?: boolean;
}

/** Steps of the sample AREA, one every 1.15 s; it stays on the last one with reduced motion. */
function useDemo() {
  const [isStill] = useState(
    () =>
      typeof matchMedia !== 'function' || matchMedia('(prefers-reduced-motion: reduce)').matches,
  );
  const [step, setStep] = useState(isStill ? 4 : 1);
  const [isPaused, setPaused] = useState(isStill);
  useEffect(() => {
    if (isPaused) return;
    const timer = setInterval(() => setStep((s) => (s + 1) % 7), 1150);
    return () => clearInterval(timer);
  }, [isPaused]);
  return { step, isPaused, toggle: () => setPaused(!isPaused) };
}

// Any full address and password sign in, but the passwords "wrong" and "motdepasse"; the fifth
// refusal blocks the account.
function SignIn({ forcedLang, onNavigate, isWrong, isBusy, isOffline, isServerDown }: Props) {
  const [lang, setLang] = useWebLang(forcedLang);
  const t = words[lang];
  const demo = useDemo();
  const [email, setEmail] = useState(rememberedEmail);
  const [password, setPassword] = useState(isWrong ? 'motdepasse' : '');
  const [isShown, setShown] = useState(false);
  const [errors, setErrors] = useState<{ email?: boolean; password?: 'empty' | 'wrong' }>(
    isWrong ? { password: 'wrong' } : {},
  );
  const [failures, setFailures] = useState(isWrong ? 1 : 0);
  const [busy, setBusy] = useState(isBusy ?? false);
  const [provider, setProvider] = useState<string>();
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const enter = () => {
    timer.current = setTimeout(() => goTo(onNavigate, webHref('areas')), 1200);
  };
  const submit = (event: FormEvent) => {
    event.preventDefault();
    const next = {
      ...(!isEmail(email) && { email: true }),
      ...(!password && { password: 'empty' as const }),
    };
    setErrors(next);
    if (next.email || next.password || isOffline) return;
    if (password === 'wrong' || password === 'motdepasse') {
      setErrors({ password: 'wrong' });
      setFailures(failures + 1);
      if (failures + 1 >= 5) goTo(onNavigate, '#/auth/locked');
      return;
    }
    rememberEmail(email);
    setBusy(true);
    enter();
  };
  const signInWith = (name: string) => {
    setProvider(name);
    enter();
  };
  const passwordError = errors.password === 'empty' ? t.noPassword : t.wrong;

  return (
    <AuthPage
      lang={lang}
      onLangChange={setLang}
      onNavigate={onNavigate}
      title={t.title}
      isTitleLarge
      tagline={t.captions[Math.min(demo.step, 4)] ?? ''}
      motion={{
        isPaused: demo.isPaused,
        pauseLabel: t.pause,
        playLabel: t.play,
        onToggle: demo.toggle,
      }}
      reached={Math.min(demo.step, 3)}
      {...(demo.step < 3 && !demo.isPaused && { activeIndex: demo.step })}
      cardLabel={t.card}
    >
      <div className="flex flex-col gap-[18px]">
        {isOffline && <Notice icon={WifiOff} title={t.offline} body={t.offlineBody} />}
        {isServerDown && <FormMessage>{t.server}</FormMessage>}
        {provider !== undefined && <FormMessage kind="success">{t.redirect(provider)}</FormMessage>}
        <div className="flex flex-col gap-3">
          <ProviderButton
            mark="Go"
            provider="google"
            label={t.google}
            onPress={() => signInWith('Google')}
          />
          <ProviderButton
            mark="Ms"
            provider="microsoft"
            label={t.microsoft}
            onPress={() => signInWith('Microsoft')}
          />
        </div>
        <AuthSeparator label={t.or} />
        <form noValidate className="flex flex-col gap-[18px]" onSubmit={submit}>
          <TextField
            label={t.email}
            type="email"
            autoComplete="email"
            value={email}
            onChange={(value) => {
              setEmail(value);
              setErrors({ ...errors, email: false });
            }}
            {...(errors.email && { error: t.badEmail })}
          />
          <div className="flex flex-col items-start gap-1 *:first:self-stretch">
            <TextField
              label={t.password}
              type={isShown ? 'text' : 'password'}
              autoComplete="current-password"
              value={password}
              onChange={(value) => {
                setPassword(value);
                const { password: _password, ...rest } = errors;
                setErrors(rest);
              }}
              action={
                <ToolButton
                  icon={isShown ? EyeOff : Eye}
                  aria-label={isShown ? t.hide : t.show}
                  onPress={() => setShown(!isShown)}
                />
              }
              {...(errors.password && { error: passwordError })}
            />
            <Link href="#/auth/forgot">{t.forgot}</Link>
          </div>
          <Button
            type="submit"
            label={busy ? t.busy : t.submit}
            isFullWidth
            isDisabled={isOffline ?? false}
            isPending={busy}
            pendingLabel={t.busy}
          />
        </form>
        <div className="flex flex-wrap items-baseline justify-center gap-x-2">
          <Text as="span" variant="label" tone="muted">
            {t.none}
          </Text>
          <Link href={webHref('sign-up')}>{t.create}</Link>
        </div>
      </div>
    </AuthPage>
  );
}

const meta: Meta<typeof SignIn> = { title: 'Web/Screens/SignIn', component: SignIn, ...webMeta };
export default meta;

type Story = StoryObj<typeof SignIn>;

export const Default: Story = {};
export const English: Story = { args: { forcedLang: 'en' } };
export const WrongPassword: Story = { args: { isWrong: true } };
export const Loading: Story = { args: { isBusy: true } };
export const Offline: Story = { args: { isOffline: true } };
export const ServerError: Story = { args: { isServerDown: true } };
export const Phone: Story = { ...atWidth('phone390') };
export const Narrow: Story = { ...atWidth('phone320') };
export const Tablet: Story = { ...atWidth('tablet820') };

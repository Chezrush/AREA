import type { Meta, StoryObj } from '@storybook/react-vite';
import { Eye, EyeOff, WifiOff } from 'lucide-react';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { AuthSeparator } from '../components/AuthLayout';
import { Button } from '../components/Button';
import { FormMessage } from '../components/FormMessage';
import { Heading } from '../components/Heading';
import { Link } from '../components/Link';
import { Notice } from '../components/Notice';
import { PasswordStrength } from '../components/PasswordStrength';
import { ProviderButton } from '../components/ProviderButton';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import { AuthPage, type AuthScreenProps, goTo, isEmail, rememberEmail } from './auth-kit';
import { atWidth, useWebLang, webHref, webMeta } from './frame';

const words = {
  fr: {
    title: 'Inscription',
    heading: 'Crée ton compte',
    google: 'Continuer avec Google',
    microsoft: 'Continuer avec Microsoft',
    or: 'ou avec ton e-mail',
    name: 'Prénom et nom',
    email: 'E-mail',
    password: 'Mot de passe',
    show: 'Afficher le mot de passe',
    hide: 'Masquer le mot de passe',
    strength: 'Solidité du mot de passe',
    scores: [
      '12 caractères au moins, dont un chiffre ou un symbole.',
      'Trop court : 12 caractères au moins, dont un chiffre ou un symbole.',
      'Presque : 12 caractères au moins, dont un chiffre ou un symbole.',
      'Solide : 12 caractères au moins, dont un chiffre ou un symbole.',
      'Très solide : long, avec majuscule, chiffre et symbole.',
    ],
    accept: 'En créant un compte, tu acceptes les',
    terms: 'conditions d’utilisation',
    and: 'et la',
    privacy: 'politique de confidentialité',
    submit: 'Créer mon compte',
    busy: 'Création…',
    already: 'Déjà un compte ?',
    signIn: 'Se connecter',
    noName: 'Entre ton prénom et ton nom.',
    badEmail: 'Entre une adresse complète, par exemple lea@example.com.',
    taken: 'Un compte existe déjà avec cet e-mail. Connecte-toi.',
    weak: 'Il faut au moins 12 caractères, dont un chiffre ou un symbole.',
    redirect: (provider: string) => `Redirection vers ${provider}…`,
    offline: 'Tu es hors ligne',
    offlineBody: 'Tu pourras créer ton compte dès que le réseau revient.',
    server: 'Le serveur ne répond pas. Ton compte n’est pas créé : réessaie.',
  },
  en: {
    title: 'Sign up',
    heading: 'Create your account',
    google: 'Continue with Google',
    microsoft: 'Continue with Microsoft',
    or: 'or with your email',
    name: 'First and last name',
    email: 'Email',
    password: 'Password',
    show: 'Show the password',
    hide: 'Hide the password',
    strength: 'Password strength',
    scores: [
      'At least 12 characters, with a digit or a symbol.',
      'Too short: at least 12 characters, with a digit or a symbol.',
      'Almost: at least 12 characters, with a digit or a symbol.',
      'Strong: at least 12 characters, with a digit or a symbol.',
      'Very strong: long, with a capital, a digit and a symbol.',
    ],
    accept: 'By creating an account, you accept the',
    terms: 'terms of use',
    and: 'and the',
    privacy: 'privacy policy',
    submit: 'Create my account',
    busy: 'Creating…',
    already: 'Already have an account?',
    signIn: 'Sign in',
    noName: 'Enter your first and last name.',
    badEmail: 'Enter a full address, such as lea@example.com.',
    taken: 'An account already exists with this email. Sign in.',
    weak: 'It takes at least 12 characters, with a digit or a symbol.',
    redirect: (provider: string) => `Redirecting to ${provider}…`,
    offline: 'You are offline',
    offlineBody: 'You can create your account as soon as the network is back.',
    server: 'The server does not answer. Your account is not created: try again.',
  },
};

/** Advice only: the server decides. */
function score(password: string): 0 | 1 | 2 | 3 | 4 {
  if (!password) return 0;
  if (password.length < 8) return 1;
  if (password.length < 12 || !/[^a-zA-Z]/.test(password)) return 2;
  return /[A-Z]/.test(password) && /\d/.test(password) && /[^a-zA-Z0-9]/.test(password) ? 4 : 3;
}

interface Props extends AuthScreenProps {
  isFilled?: boolean;
  isBusy?: boolean;
  isOffline?: boolean;
  isServerDown?: boolean;
}

// "taken@example.com" already has an account.
function SignUp({ forcedLang, onNavigate, isFilled, isBusy, isOffline, isServerDown }: Props) {
  const [lang, setLang] = useWebLang(forcedLang);
  const t = words[lang];
  const [name, setName] = useState(isFilled ? 'Léa Martin' : '');
  const [email, setEmail] = useState(isFilled ? 'lea@example.com' : '');
  const [password, setPassword] = useState(isFilled ? 'sirop-de-grenadine' : '');
  const [isShown, setShown] = useState(false);
  const [isSent, setSent] = useState(false);
  const [busy, setBusy] = useState(isBusy ?? false);
  const [provider, setProvider] = useState<string>();
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const errors = {
    ...(!name.trim() && { name: t.noName }),
    ...(!isEmail(email)
      ? { email: t.badEmail }
      : email === 'taken@example.com' && { email: t.taken }),
    ...(score(password) < 3 && { password: t.weak }),
  };
  const shown: typeof errors = isSent ? errors : {};
  const submit = (event: FormEvent) => {
    event.preventDefault();
    setSent(true);
    if (Object.keys(errors).length > 0 || isOffline) return;
    rememberEmail(email);
    setBusy(true);
    timer.current = setTimeout(() => goTo(onNavigate, '#/auth/confirm'), 1200);
  };
  const signUpWith = (who: string) => {
    setProvider(who);
    timer.current = setTimeout(() => goTo(onNavigate, webHref('areas')), 1200);
  };

  return (
    <AuthPage
      lang={lang}
      onLangChange={setLang}
      onNavigate={onNavigate}
      title={t.title}
      cardLabel={t.heading}
    >
      <div className="flex flex-col gap-[18px]">
        <Heading level={2} size="title">
          {t.heading}
        </Heading>
        {isOffline && <Notice icon={WifiOff} title={t.offline} body={t.offlineBody} />}
        {isServerDown && <FormMessage>{t.server}</FormMessage>}
        {provider !== undefined && <FormMessage kind="success">{t.redirect(provider)}</FormMessage>}
        <div className="flex flex-col gap-3">
          <ProviderButton
            mark="Go"
            provider="google"
            label={t.google}
            onPress={() => signUpWith('Google')}
          />
          <ProviderButton
            mark="Ms"
            provider="microsoft"
            label={t.microsoft}
            onPress={() => signUpWith('Microsoft')}
          />
        </div>
        <AuthSeparator label={t.or} />
        <form noValidate className="flex flex-col gap-[18px]" onSubmit={submit}>
          <TextField
            label={t.name}
            autoComplete="name"
            value={name}
            onChange={setName}
            {...(shown.name !== undefined && { error: shown.name })}
          />
          <TextField
            label={t.email}
            type="email"
            autoComplete="email"
            value={email}
            onChange={setEmail}
            {...(shown.email !== undefined && { error: shown.email })}
          />
          <div className="flex flex-col gap-[7px]">
            <TextField
              label={t.password}
              type={isShown ? 'text' : 'password'}
              autoComplete="new-password"
              value={password}
              onChange={setPassword}
              action={
                <ToolButton
                  icon={isShown ? EyeOff : Eye}
                  aria-label={isShown ? t.hide : t.show}
                  onPress={() => setShown(!isShown)}
                />
              }
              {...(shown.password !== undefined && { error: shown.password })}
            />
            <PasswordStrength
              label={t.strength}
              score={score(password)}
              message={t.scores[score(password)] ?? ''}
            />
          </div>
          <Text variant="caption" tone="muted">
            {t.accept} {/* No board draws these pages yet: the words are not links. */}
            {t.terms} {t.and} {t.privacy}.
          </Text>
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
            {t.already}
          </Text>
          <Link href={webHref('sign-in')}>{t.signIn}</Link>
        </div>
      </div>
    </AuthPage>
  );
}

const meta: Meta<typeof SignUp> = { title: 'Web/Screens/SignUp', component: SignUp, ...webMeta };
export default meta;

type Story = StoryObj<typeof SignUp>;

export const Default: Story = {};
export const Filled: Story = { args: { isFilled: true } };
export const English: Story = { args: { forcedLang: 'en' } };
export const Loading: Story = { args: { isFilled: true, isBusy: true } };
export const Offline: Story = { args: { isOffline: true } };
export const ServerError: Story = { args: { isFilled: true, isServerDown: true } };
export const Phone: Story = { ...atWidth('phone390'), args: { isFilled: true } };
export const Narrow: Story = { ...atWidth('phone320') };
export const Tablet: Story = { ...atWidth('tablet820') };

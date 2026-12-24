import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { AtSign, Eye, EyeOff, Lock, Server } from 'lucide-react-native';
import { useEffect, useState } from 'react';
import { View } from 'react-native';
import { Button } from '../components/Button';
import { Divider } from '../components/Divider';
import { FormMessage } from '../components/FormMessage';
import { Link } from '../components/Link';
import { Logo } from '../components/Logo';
import { ScreenTitle } from '../components/ScreenTitle';
import { ServiceDrop } from '../components/ServiceDrop';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { ToolButton } from '../components/ToolButton';
import {
  type Lang,
  PhoneFrame,
  type PhonePlatform,
  PhoneScroll,
  screenParameters,
  useCopy,
  useGo,
} from './frame';
import { SystemBrowser } from './system';

const copy = {
  fr: {
    title: 'Connexion',
    server: 'area.example.com',
    changeServer: 'Change de serveur',
    google: 'Continuer avec Google',
    microsoft: 'Continuer avec Microsoft',
    or: 'ou avec ton e-mail',
    email: 'E-mail',
    password: 'Mot de passe',
    show: 'Afficher le mot de passe',
    hide: 'Masquer le mot de passe',
    forgot: 'Mot de passe oublié ?',
    external: 'S’ouvre dans le navigateur',
    submit: 'Se connecter',
    submitting: 'Connexion…',
    none: 'Pas encore de compte ? ',
    create: 'Créer un compte',
    emailError: 'Écris une adresse complète, comme nom@example.com.',
    passwordError: 'Écris ton mot de passe.',
    refused:
      'E-mail ou mot de passe incorrect. Vérifie les deux, ou choisis « Mot de passe oublié ».',
  },
  en: {
    title: 'Sign in',
    server: 'area.example.com',
    changeServer: 'Changes the server',
    google: 'Continue with Google',
    microsoft: 'Continue with Microsoft',
    or: 'or with your e-mail',
    email: 'E-mail',
    password: 'Password',
    show: 'Show the password',
    hide: 'Hide the password',
    forgot: 'Forgot your password?',
    external: 'Opens in the browser',
    submit: 'Sign in',
    submitting: 'Signing in…',
    none: 'No account yet? ',
    create: 'Create an account',
    emailError: 'Write a full address, such as name@example.com.',
    passwordError: 'Write your password.',
    refused: 'Wrong e-mail or password. Check both, or choose “Forgot your password?”.',
  },
};

const hosts = {
  google: { name: 'Google', host: 'accounts.google.com' },
  microsoft: { name: 'Microsoft', host: 'login.microsoftonline.com' },
} as const;

export const isEmail = (value: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);

/** Signing in with a provider or with an e-mail and a password. */
export function SignInScreen({ platform, lang }: { platform: PhonePlatform; lang?: Lang }) {
  const [provider, setProvider] = useState<keyof typeof hosts>();
  return (
    <PhoneFrame
      platform={platform}
      {...(lang && { lang })}
      {...(provider && {
        overlay: (
          <SignedInByProvider
            platform={platform}
            provider={provider}
            onClose={() => setProvider(undefined)}
          />
        ),
      })}
    >
      <SignInForm onProvider={setProvider} />
    </PhoneFrame>
  );
}

function SignedInByProvider({
  platform,
  provider,
  onClose,
}: {
  platform: PhonePlatform;
  provider: keyof typeof hosts;
  onClose: () => void;
}) {
  const go = useGo();
  return (
    <SystemBrowser
      platform={platform}
      provider={hosts[provider].name}
      host={hosts[provider].host}
      account="lea@example.com"
      onClose={onClose}
      onAllow={() => {
        onClose();
        go('home');
      }}
    />
  );
}

function SignInForm({ onProvider }: { onProvider: (provider: keyof typeof hosts) => void }) {
  const words = useCopy(copy);
  const go = useGo();
  const [email, setEmail] = useState('lea@example.com');
  const [password, setPassword] = useState('unephrasesecrete');
  const [isShown, setShown] = useState(false);
  const [isSent, setSent] = useState(false);
  const [isPending, setPending] = useState(false);
  const [isRefused, setRefused] = useState(false);
  const emailError = isSent && !isEmail(email) ? words.emailError : undefined;
  const passwordError = isSent && password === '' ? words.passwordError : undefined;
  useEffect(() => {
    if (!isPending) return;
    const timer = setTimeout(() => {
      setPending(false);
      // The sample account refuses a password shorter than the 12 characters it was made with.
      if (password.length < 12) setRefused(true);
      else go('home');
    }, 900);
    return () => clearTimeout(timer);
  }, [isPending, password, go]);
  const submit = () => {
    setSent(true);
    setRefused(false);
    if (isEmail(email) && password !== '') setPending(true);
  };
  return (
    <PhoneScroll hasTabs={false} style={{ gap: 14 }}>
      <View
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 10,
          minHeight: 48,
        }}
      >
        <Logo />
        <Button
          label={words.server}
          icon={Server}
          variant="soft"
          size="sm"
          accessibilityHint={words.changeServer}
          onPress={() => go('server', 'found')}
        />
      </View>
      <View style={{ marginTop: 22, marginBottom: 8 }}>
        <ScreenTitle>{words.title}</ScreenTitle>
      </View>
      <View style={{ gap: 10 }}>
        <Button
          label={words.google}
          variant="soft"
          isFullWidth
          leading={<ServiceDrop mark="Go" provider="google" size="sm" />}
          onPress={() => onProvider('google')}
        />
        <Button
          label={words.microsoft}
          variant="soft"
          isFullWidth
          leading={<ServiceDrop mark="Ms" provider="microsoft" size="sm" />}
          onPress={() => onProvider('microsoft')}
        />
      </View>
      <Divider label={words.or} />
      {isRefused && <FormMessage>{words.refused}</FormMessage>}
      <TextField
        label={words.email}
        type="email"
        autoComplete="email"
        icon={AtSign}
        value={email}
        onChange={setEmail}
        {...(emailError && { error: emailError })}
      />
      <TextField
        label={words.password}
        type={isShown ? 'text' : 'password'}
        autoComplete="current-password"
        icon={Lock}
        value={password}
        onChange={setPassword}
        {...(passwordError && { error: passwordError })}
        action={
          <ToolButton
            icon={isShown ? EyeOff : Eye}
            aria-label={isShown ? words.hide : words.show}
            onPress={() => setShown(!isShown)}
          />
        }
      />
      <Link href="https://area.example.com/password" external newTabLabel={words.external}>
        {words.forgot}
      </Link>
      <Button
        label={words.submit}
        isFullWidth
        isPending={isPending}
        pendingLabel={words.submitting}
        onPress={submit}
      />
      <View style={{ marginTop: 18 }}>
        <Text variant="strong" isCentered>
          {words.none}
          <Link href="#signup" isInline onPress={() => go('signup')}>
            {words.create}
          </Link>
        </Text>
      </View>
    </PhoneScroll>
  );
}

const meta = {
  title: 'Mobile/Screens/SignIn',
  parameters: screenParameters,
  excludeStories: /Screen$|^isEmail$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <SignInScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <SignInScreen platform="android" /> };
export const EnglishIos: StoryObj = { render: () => <SignInScreen platform="ios" lang="en" /> };

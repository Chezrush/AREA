import type { Meta, StoryObj } from '@storybook/react-native-web-vite';
import { AtSign, Eye, EyeOff, Lock, User } from 'lucide-react-native';
import { useState } from 'react';
import { View } from 'react-native';
import { AppBar } from '../components/AppBar';
import { Button } from '../components/Button';
import { Divider } from '../components/Divider';
import { Link } from '../components/Link';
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
import { isEmail } from './SignIn.stories';
import { SystemBrowser } from './system';

const copy = {
  fr: {
    back: 'Retour à la connexion',
    title: 'Bienvenue',
    google: 'S’inscrire avec Google',
    microsoft: 'S’inscrire avec Microsoft',
    or: 'ou avec ton e-mail',
    name: 'Prénom et nom',
    email: 'E-mail',
    password: 'Mot de passe',
    hint: '12 caractères au moins. Une phrase entière marche très bien.',
    show: 'Afficher le mot de passe',
    hide: 'Masquer le mot de passe',
    submit: 'Créer mon compte',
    nameError: 'Écris ton prénom et ton nom.',
    emailError: 'Écris une adresse complète, comme nom@example.com.',
    passwordError: (left: number) => `Encore ${left} caractères : il en faut 12 au moins.`,
    accept: 'En créant un compte, tu acceptes les ',
    terms: 'conditions d’utilisation',
    and: ' et la ',
    privacy: 'politique de confidentialité',
    external: 'S’ouvre dans le navigateur',
  },
  en: {
    back: 'Back to sign in',
    title: 'Welcome',
    google: 'Sign up with Google',
    microsoft: 'Sign up with Microsoft',
    or: 'or with your e-mail',
    name: 'First and last name',
    email: 'E-mail',
    password: 'Password',
    hint: 'At least 12 characters. A whole sentence works very well.',
    show: 'Show the password',
    hide: 'Hide the password',
    submit: 'Create my account',
    nameError: 'Write your first and last name.',
    emailError: 'Write a full address, such as name@example.com.',
    passwordError: (left: number) => `${left} more characters: at least 12 are needed.`,
    accept: 'By creating an account, you accept the ',
    terms: 'terms of use',
    and: ' and the ',
    privacy: 'privacy policy',
    external: 'Opens in the browser',
  },
};

const hosts = {
  google: { name: 'Google', host: 'accounts.google.com' },
  microsoft: { name: 'Microsoft', host: 'login.microsoftonline.com' },
} as const;

/** Creating an account, with a provider or with an e-mail. */
export function SignUpScreen({ platform, lang }: { platform: PhonePlatform; lang?: Lang }) {
  const [provider, setProvider] = useState<keyof typeof hosts>();
  return (
    <PhoneFrame
      platform={platform}
      {...(lang && { lang })}
      {...(provider && {
        overlay: (
          <SignedUpByProvider
            platform={platform}
            provider={provider}
            onClose={() => setProvider(undefined)}
          />
        ),
      })}
    >
      <SignUpForm onProvider={setProvider} />
    </PhoneFrame>
  );
}

function SignedUpByProvider({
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

function SignUpForm({ onProvider }: { onProvider: (provider: keyof typeof hosts) => void }) {
  const words = useCopy(copy);
  const go = useGo();
  const [name, setName] = useState('Léa Martin');
  const [email, setEmail] = useState('lea@example.com');
  const [password, setPassword] = useState('unephrasesecrete');
  const [isShown, setShown] = useState(false);
  const [isSent, setSent] = useState(false);
  const isValid = name.trim() !== '' && isEmail(email) && password.length >= 12;
  const submit = () => {
    setSent(true);
    if (isValid) go('confirm');
  };
  return (
    <PhoneScroll hasTabs={false} style={{ gap: 14 }}>
      <AppBar onBack={() => go('signin')} backLabel={words.back} />
      <View style={{ marginTop: 8 }}>
        <ScreenTitle>{words.title}</ScreenTitle>
      </View>
      <View style={{ gap: 10, marginTop: 8 }}>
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
      <TextField
        label={words.name}
        autoComplete="name"
        icon={User}
        value={name}
        onChange={setName}
        {...(isSent && name.trim() === '' && { error: words.nameError })}
      />
      <TextField
        label={words.email}
        type="email"
        autoComplete="email"
        icon={AtSign}
        value={email}
        onChange={setEmail}
        {...(isSent && !isEmail(email) && { error: words.emailError })}
      />
      <TextField
        label={words.password}
        type={isShown ? 'text' : 'password'}
        autoComplete="new-password"
        icon={Lock}
        value={password}
        onChange={setPassword}
        hint={words.hint}
        {...(isSent &&
          password.length < 12 && { error: words.passwordError(12 - password.length) })}
        action={
          <ToolButton
            icon={isShown ? EyeOff : Eye}
            aria-label={isShown ? words.hide : words.show}
            onPress={() => setShown(!isShown)}
          />
        }
      />
      <Button label={words.submit} isFullWidth onPress={submit} />
      <Text variant="label" tone="muted" isCentered>
        {words.accept}
        <Link isInline external newTabLabel={words.external} href="https://area.example.com/terms">
          {words.terms}
        </Link>
        {words.and}
        <Link
          isInline
          external
          newTabLabel={words.external}
          href="https://area.example.com/privacy"
        >
          {words.privacy}
        </Link>
        .
      </Text>
    </PhoneScroll>
  );
}

const meta = {
  title: 'Mobile/Screens/SignUp',
  parameters: screenParameters,
  excludeStories: /Screen$/,
} satisfies Meta;

export default meta;

export const Ios: StoryObj = { render: () => <SignUpScreen platform="ios" /> };
export const Android: StoryObj = { render: () => <SignUpScreen platform="android" /> };
export const EnglishIos: StoryObj = { render: () => <SignUpScreen platform="ios" lang="en" /> };

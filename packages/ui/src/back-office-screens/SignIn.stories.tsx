import type { Meta, StoryObj } from '@storybook/react-vite';
import { AtSign, KeyRound, Lock, Repeat, ShieldX } from 'lucide-react';
import { type FormEvent, useState } from 'react';
import { RouterProvider } from 'react-aria-components';
import { AuthLayout } from '../components/AuthLayout';
import { Button } from '../components/Button';
import { CodeInput } from '../components/CodeInput';
import { Link } from '../components/Link';
import { Logo } from '../components/Logo';
import { ServiceDrop } from '../components/ServiceDrop';
import { Text } from '../components/Text';
import { TextField } from '../components/TextField';
import { createToasts, ToastRegion } from '../components/Toast';
import { adminHref, openScreen, screenMeta } from './frame';

const toasts = createToasts();

type Step = 'password' | 'code' | 'refused';

interface ScreenProps {
  initialStep?: Step;
  environment?: 'production' | 'staging';
  /** Shows the message of a wrong password, or of a wrong code. */
  isWrong?: boolean;
  onNavigate?: (href: string) => void;
}

// Any address of the team and any password open the second step, but the word "wrong"; any code
// opens the back-office, but six zeros.
function SignIn({
  initialStep = 'password',
  environment = 'production',
  isWrong = false,
  onNavigate,
}: ScreenProps) {
  const [step, setStep] = useState<Step>(initialStep);
  const [email, setEmail] = useState(
    initialStep === 'refused' ? 'lea@example.com' : 'camille.roux@area.example',
  );
  const [password, setPassword] = useState(isWrong ? 'wrong' : '');
  const [triesLeft, setTriesLeft] = useState(isWrong && initialStep === 'password' ? 4 : 5);
  const [code, setCode] = useState('');
  const [isCodeRefused, setCodeRefused] = useState(isWrong && initialStep === 'code');

  const enter = () =>
    onNavigate ? onNavigate(adminHref('overview')) : void openScreen(adminHref('overview'));
  const passwordError =
    triesLeft === 0
      ? 'Too many attempts. Sign-in is blocked for 15 minutes.'
      : triesLeft < 5
        ? `Wrong email or password. ${triesLeft} attempts left before a 15-minute block.`
        : undefined;

  const submitPassword = (event: FormEvent) => {
    event.preventDefault();
    if (triesLeft === 0) return;
    if (!password || password === 'wrong') setTriesLeft(triesLeft - 1);
    else if (email.endsWith('@area.example')) setStep('code');
    else setStep('refused');
  };
  const submitCode = (event: FormEvent) => {
    event.preventDefault();
    if (code.length < 6 || code === '000000') setCodeRefused(true);
    else enter();
  };

  const app = (
    <Link href="/" external newTabLabel="(new tab)">
      Open the AREA app
    </Link>
  );
  const title = { password: 'Sign in', code: 'Verification', refused: 'Access refused' }[step];

  return (
    <RouterProvider
      navigate={(href) => {
        if (href === '?step=forgot') {
          toasts.show({ kind: 'success', message: `A reset link is sent to ${email}.` });
          return;
        }
        if (href !== '?step=password') return;
        setStep('password');
        setCode('');
        setCodeRefused(false);
      }}
    >
      <AuthLayout
        isCentered
        logo={<Logo />}
        cardLabel={title}
        admin={{
          brandTag: 'Admin',
          title,
          environment: {
            env: environment,
            label: environment === 'production' ? 'Production' : 'Staging',
          },
          ...(step === 'password' && { intro: 'With your AREA account. A second step follows.' }),
          ...(step === 'code' && {
            intro: 'Type the 6-digit code of your authenticator app.',
            back: { href: '?step=password', label: email },
          }),
          footer: (
            <>
              admin.area.example · reserved to the AREA team ·<br />
              {app}
            </>
          ),
        }}
      >
        {step === 'password' && (
          <form noValidate className="flex flex-col gap-4" onSubmit={submitPassword}>
            <TextField
              label="Email"
              type="email"
              autoComplete="email"
              icon={AtSign}
              value={email}
              onChange={setEmail}
            />
            <TextField
              label="Password"
              type="password"
              autoComplete="current-password"
              icon={Lock}
              value={password}
              onChange={setPassword}
              {...(passwordError !== undefined && { error: passwordError })}
            />
            <Button label="Continue" type="submit" isFullWidth isDisabled={triesLeft === 0} />
            <div>
              <Link href="?step=forgot">Forgot your password?</Link>
            </div>
          </form>
        )}
        {step === 'code' && (
          <form noValidate className="flex flex-col gap-4" onSubmit={submitCode}>
            <CodeInput
              label="Verification code"
              digitLabel={(index) => `Digit ${index + 1}`}
              value={code}
              onChange={(next) => {
                setCode(next);
                setCodeRefused(false);
              }}
              {...(isCodeRefused && {
                error: 'Wrong or expired code. A new one appears in your app every 30 seconds.',
              })}
            />
            <Button label="Verify" type="submit" isFullWidth />
            <Button
              label="Use a security key"
              icon={KeyRound}
              variant="soft"
              isFullWidth
              onPress={() => toasts.show({ message: 'Waiting for your security key…' })}
            />
            <Text variant="caption">
              No access to your app? Ask an administrator to reset your second step, from Team and
              roles.
            </Text>
          </form>
        )}
        {step === 'refused' && (
          <>
            <span className="-order-1 flex [&_svg]:size-5">
              <ServiceDrop mark="" icon={ShieldX} color="grenadine" size="lg" />
            </span>
            <Text variant="strong">
              The account <b>{email}</b> has no role in the AREA team.
            </Text>
            <Text>
              The back-office is reserved to team members with a role (Read only, Support, Ops,
              Privacy, Product or Administrator). If you need one, ask an administrator.
            </Text>
            <Button
              label="Switch account"
              icon={Repeat}
              isFullWidth
              onPress={() => setStep('password')}
            />
            <Button label="Open the AREA app" variant="soft" isFullWidth href="/" />
          </>
        )}
      </AuthLayout>
      <ToastRegion toasts={toasts} label="Notifications" closeLabel="Close" />
    </RouterProvider>
  );
}

const meta: Meta = { title: 'Back-office/Screens/SignIn', ...screenMeta };

export default meta;

export const Default: StoryObj<ScreenProps> = { render: (args) => <SignIn {...args} /> };
export const WrongPassword: StoryObj = { render: () => <SignIn isWrong /> };
export const Staging: StoryObj = { render: () => <SignIn environment="staging" /> };
export const Verification: StoryObj = { render: () => <SignIn initialStep="code" /> };
export const WrongCode: StoryObj = { render: () => <SignIn initialStep="code" isWrong /> };
export const Refused: StoryObj = { render: () => <SignIn initialStep="refused" /> };

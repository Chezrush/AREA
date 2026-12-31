import type { Schema } from '@area/api-client';
import { FormMessage, Link, Text } from '@area/ui';
import { useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation } from 'react-router';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors, useLogin } from '@/features/auth/accountActions';
import { LockedNotice } from '@/features/auth/LockedNotice';
import { LoginForm } from '@/features/auth/LoginForm';
import { SecondStepForm } from '@/features/auth/SecondStepForm';
import { errorMessage } from '@/i18n/errorMessage';

/** Login page, at `/login`. {@link GuestRoute} leaves it once the session is open. */
export function LoginPage() {
  const { t } = useTranslation();
  const login = useLogin();
  const [challenge, setChallenge] = useState<Schema<'SecondStepRequired'>>();
  const [isExpired, setExpired] = useState(false);
  // A staff account without its authenticator application: no screen sets it up yet.
  const [isEnrolmentRequired, setEnrolmentRequired] = useState(false);
  // Set once the second step has been left: the form takes the focus back.
  const [isBack, setBack] = useState(false);
  const [lockedUntil, setLockedUntil] = useState<number>();
  const unlock = useCallback(() => setLockedUntil(undefined), []);
  const isPasswordReset = useLocation().state?.isPasswordReset === true;

  if (challenge) {
    return (
      <AuthPage title={t('login.secondStep.title.default')}>
        <SecondStepForm
          challenge={challenge}
          onBack={() => {
            setBack(true);
            setChallenge(undefined);
          }}
          onExpired={() => {
            setExpired(true);
            setBack(true);
            setChallenge(undefined);
          }}
        />
      </AuthPage>
    );
  }

  return (
    <AuthPage title={t('login.title.default')}>
      {isExpired && <FormMessage>{errorMessage(t, 'auth.challenge_expired')}</FormMessage>}
      {isEnrolmentRequired && <FormMessage>{t('login.staffEnrolment.default')}</FormMessage>}
      {isPasswordReset && (
        <FormMessage kind="success">{t('resetPassword.done.default')}</FormMessage>
      )}
      <LockedNotice until={lockedUntil} onOver={unlock} />
      <LoginForm
        hasInitialFocus={isBack}
        isLocked={lockedUntil !== undefined}
        // Another address has its own limit.
        onEmailChange={unlock}
        onSubmit={(credentials) => {
          setExpired(false);
          setEnrolmentRequired(false);
          return login.mutateAsync(credentials).then(
            (result) => {
              if ('enrolmentRequired' in result && result.enrolmentRequired) {
                setEnrolmentRequired(true);
              } else if ('challenge' in result) setChallenge(result);
              return undefined;
            },
            (error) => {
              const errors = credentialsErrors(error);
              if (!errors.retryAfter) return errors;
              // The notice says it all: no second message on the form.
              setLockedUntil(Date.now() + errors.retryAfter * 1000);
              return undefined;
            },
          );
        }}
      />
      <div className="flex justify-center">
        <Link href="/forgot-password">{t('login.forgot.default')}</Link>
      </div>
      <div className="flex flex-wrap items-baseline justify-center gap-x-2">
        <Text as="span" variant="label" tone="muted">
          {t('login.noAccount.default')}
        </Text>
        <Link href="/register">{t('register.title.default')}</Link>
      </div>
    </AuthPage>
  );
}

import { Link, Text } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors, useLogin } from '@/features/auth/accountActions';
import { LoginForm } from '@/features/auth/LoginForm';

/** Login page, at `/login`. {@link GuestRoute} leaves it once the session is open. */
export function LoginPage() {
  const { t } = useTranslation();
  const login = useLogin();

  return (
    <AuthPage title={t('login.title.default')}>
      <LoginForm
        onSubmit={(credentials) =>
          login.mutateAsync(credentials).then(() => undefined, credentialsErrors)
        }
      />
      <div className="flex flex-wrap items-baseline justify-center gap-x-2">
        <Text as="span" variant="label" tone="muted">
          {t('login.noAccount.default')}
        </Text>
        <Link href="/register">{t('register.title.default')}</Link>
      </div>
    </AuthPage>
  );
}

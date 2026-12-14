import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { usePageTitle } from '@/components/usePageTitle';
import { credentialsErrors, useLogin } from '@/features/auth/accountActions';
import { LoginForm } from '@/features/auth/LoginForm';

/** Login page, at `/login`. {@link GuestRoute} leaves it once the session is open. */
export function LoginPage() {
  const { t } = useTranslation();
  const login = useLogin();
  usePageTitle(t('login.title.default'));

  return (
    <>
      <h1 tabIndex={-1}>{t('login.title.default')}</h1>
      <LoginForm
        onSubmit={(credentials) =>
          login.mutateAsync(credentials).then(() => undefined, credentialsErrors)
        }
      />
      <p>
        {t('login.noAccount.default')} <Link to="/register">{t('register.title.default')}</Link>
      </p>
    </>
  );
}

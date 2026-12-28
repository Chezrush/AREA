import { Link, Text } from '@area/ui';
import { Mail } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AuthNotice } from '@/features/auth/AuthNotice';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors, useRegister } from '@/features/auth/accountActions';
import { RegisterForm } from '@/features/auth/RegisterForm';

/** Registration page, at `/register`. Once the account exists, it says to open the email. */
export function RegisterPage() {
  const { t } = useTranslation();
  const register = useRegister();
  const [sentTo, setSentTo] = useState<string>();

  if (sentTo) {
    return (
      <AuthPage title={t('emailSent.title.default')}>
        <AuthNotice icon={Mail} color="curacao">
          <Text>{t('emailSent.message.default', { email: sentTo })}</Text>
          <Text variant="label" tone="muted">
            {t('emailSent.help.default')}
          </Text>
        </AuthNotice>
      </AuthPage>
    );
  }

  return (
    <AuthPage title={t('register.title.default')}>
      <RegisterForm
        onSubmit={(credentials) =>
          register.mutateAsync(credentials).then(({ email }) => {
            setSentTo(email);
            return undefined;
          }, credentialsErrors)
        }
      />
      <div className="flex flex-wrap items-baseline justify-center gap-x-2">
        <Text as="span" variant="label" tone="muted">
          {t('register.hasAccount.default')}
        </Text>
        <Link href="/login">{t('login.title.default')}</Link>
      </div>
    </AuthPage>
  );
}

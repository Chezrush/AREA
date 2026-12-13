import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { usePageTitle } from '@/components/usePageTitle';
import { credentialsErrors, useRegister } from '@/features/auth/accountActions';
import { focusOnMount } from '@/features/auth/focusOnMount';
import { RegisterForm } from '@/features/auth/RegisterForm';

/** Registration page, at `/register`. Once the account exists, it says to open the email. */
export function RegisterPage() {
  const { t } = useTranslation();
  const register = useRegister();
  const [sentTo, setSentTo] = useState<string>();
  usePageTitle(t(sentTo ? 'emailSent.title.default' : 'register.title.default'));

  if (sentTo) {
    return (
      <>
        <h1 key="sent" ref={focusOnMount} tabIndex={-1}>
          {t('emailSent.title.default')}
        </h1>
        <p>{t('emailSent.message.default', { email: sentTo })}</p>
        <p>{t('emailSent.help.default')}</p>
      </>
    );
  }

  return (
    <>
      <h1 key="form" tabIndex={-1}>
        {t('register.title.default')}
      </h1>
      <RegisterForm
        onSubmit={(credentials) =>
          register.mutateAsync(credentials).then(({ email }) => {
            setSentTo(email);
            return undefined;
          }, credentialsErrors)
        }
      />
      <p>
        {t('register.hasAccount.default')} <Link to="/login">{t('login.title.default')}</Link>
      </p>
    </>
  );
}

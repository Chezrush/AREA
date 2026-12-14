import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, useLocation, useNavigate } from 'react-router';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { usePageTitle } from '@/components/usePageTitle';
import { useConfirmEmail } from '@/features/auth/accountActions';
import { focusOnMount } from '@/features/auth/focusOnMount';
import { errorMessage } from '@/i18n/errorMessage';

/** Page opened by the link of the confirmation email, at `/confirm-email#token=…`. */
export function ConfirmEmailPage() {
  const { t } = useTranslation();
  const { hash, pathname } = useLocation();
  const navigate = useNavigate();
  const confirm = useConfirmEmail();
  const [token] = useState(() => new URLSearchParams(hash.slice(1)).get('token'));
  const state = confirm.isSuccess ? 'done' : 'default';
  const errorCode = token ? confirm.error?.message : 'auth.invalid_confirmation_token';
  usePageTitle(t(`confirmEmail.title.${state}`));

  // Keeps the token out of the address bar and of the browser history.
  useEffect(() => {
    if (hash) navigate(pathname, { replace: true });
  }, [hash, pathname, navigate]);

  if (confirm.isSuccess) {
    return (
      <>
        <h1 key="done" ref={focusOnMount} tabIndex={-1}>
          {t('confirmEmail.title.done')}
        </h1>
        <p>{t('confirmEmail.message.done')}</p>
        <p>
          <Link to="/login">{t('login.title.default')}</Link>
        </p>
      </>
    );
  }

  return (
    <>
      <h1 key="confirm" tabIndex={-1}>
        {t('confirmEmail.title.default')}
      </h1>
      {errorCode && <Alert>{errorMessage(t, errorCode)}</Alert>}
      {token && (
        <>
          <p>{t('confirmEmail.message.default')}</p>
          <Button
            isPending={confirm.isPending}
            pendingLabel={t('confirmEmail.submit.pending')}
            onPress={() => confirm.mutate(token)}
          >
            {t('confirmEmail.submit.default')}
          </Button>
        </>
      )}
    </>
  );
}

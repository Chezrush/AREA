import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, useLocation, useNavigate } from 'react-router';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { focusOnMount } from '@/components/focusOnMount';
import { TextField } from '@/components/TextField';
import { usePageTitle } from '@/components/usePageTitle';
import { credentialsErrors, useConfirmEmail } from '@/features/auth/accountActions';
import styles from '@/features/auth/CredentialsForm.module.css';
import { errorMessage } from '@/i18n/errorMessage';

/** Page opened by the link of the confirmation email, at `/confirm-email#token=…`. */
export function ConfirmEmailPage() {
  const { t } = useTranslation();
  const { hash, pathname } = useLocation();
  const navigate = useNavigate();
  const confirm = useConfirmEmail();
  const [token] = useState(() => new URLSearchParams(hash.slice(1)).get('token'));
  const [password, setPassword] = useState('');
  const passwordField = useRef<HTMLInputElement>(null);
  const state = confirm.isSuccess ? 'done' : 'default';
  const refusal = confirm.error
    ? credentialsErrors(confirm.error)
    : ({} as ReturnType<typeof credentialsErrors>);
  const errorCode = token ? refusal.form : 'auth.invalid_confirmation_token';
  usePageTitle(t(`confirmEmail.title.${state}`));

  // Keeps the token out of the address bar and of the browser history.
  useEffect(() => {
    if (hash) navigate(pathname, { replace: true });
  }, [hash, pathname, navigate]);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!token) return;
    // The server refuses an empty password, with a message on the field.
    confirm.mutate({ token, password }, { onError: () => passwordField.current?.focus() });
  };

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
        <form className={styles.form} noValidate onSubmit={submit}>
          <p>{t('confirmEmail.message.default')}</p>
          <TextField
            inputRef={passwordField}
            type="password"
            autoComplete="current-password"
            isRequired
            label={t('fields.password.default')}
            value={password}
            onChange={setPassword}
            error={refusal.password && errorMessage(t, refusal.password, 'password')}
          />
          <Button
            type="submit"
            isPending={confirm.isPending}
            pendingLabel={t('confirmEmail.submit.pending')}
          >
            {t('confirmEmail.submit.default')}
          </Button>
        </form>
      )}
    </>
  );
}

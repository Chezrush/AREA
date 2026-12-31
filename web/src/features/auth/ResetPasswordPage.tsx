import { Button, FormMessage, Link, TextField } from '@area/ui';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation, useNavigate } from 'react-router';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors } from '@/features/auth/accountActions';
import { useResetPassword } from '@/features/auth/passwordReset';
import { errorMessage } from '@/i18n/errorMessage';

const DEAD_LINK = 'auth.invalid_reset_token';

const tokenOf = (hash: string) => new URLSearchParams(hash.slice(1)).get('token');

/** Page opened by the link of the reset email, at `/reset-password#token=…`. */
export function ResetPasswordPage() {
  const { t } = useTranslation();
  const { hash, pathname } = useLocation();
  const navigate = useNavigate();
  const reset = useResetPassword();
  const [token, setToken] = useState(() => tokenOf(hash));
  const [password, setPassword] = useState('');
  const passwordField = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const refusal = reset.error
    ? credentialsErrors(reset.error)
    : ({} as ReturnType<typeof credentialsErrors>);
  const errorCode = token ? refusal.form : DEAD_LINK;
  const isDead = errorCode === DEAD_LINK;

  // Keeps the token out of the address bar and of the browser history. Another link opened in the
  // same tab only changes the fragment: its token replaces the former one and its refusal.
  const clearRefusal = reset.reset;
  useEffect(() => {
    if (!hash) return;
    const next = tokenOf(hash);
    if (next) {
      setToken(next);
      clearRefusal();
    }
    navigate(pathname, { replace: true });
  }, [hash, pathname, navigate, clearRefusal]);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!token) return;
    // The server refuses a short password, with a message on the field.
    reset.mutate(
      { token, password },
      {
        onSuccess: () => navigate('/login', { replace: true, state: { isPasswordReset: true } }),
        onError: () => passwordField.current?.focus(),
      },
    );
  };

  return (
    <AuthPage isOpenToUsers title={t('resetPassword.title.default')}>
      {errorCode && <FormMessage>{errorMessage(t, errorCode)}</FormMessage>}
      {isDead ? (
        <Link href="/forgot-password">{t('resetPassword.again.default')}</Link>
      ) : (
        <form className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
          <TextField
            inputRef={passwordField}
            type="password"
            autoComplete="new-password"
            isRequired
            label={t('resetPassword.password.label')}
            hint={t('fields.password.hint')}
            value={password}
            onChange={setPassword}
            error={refusal.password && errorMessage(t, refusal.password, 'password')}
          />
          <Button
            type="submit"
            isFullWidth
            label={t('resetPassword.submit.default')}
            isPending={reset.isPending}
            pendingLabel={t('resetPassword.submit.pending')}
          />
        </form>
      )}
    </AuthPage>
  );
}

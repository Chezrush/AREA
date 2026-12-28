import { Button, FormMessage, Link, Text, TextField } from '@area/ui';
import { Check } from 'lucide-react';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation, useNavigate } from 'react-router';
import { AuthNotice } from '@/features/auth/AuthNotice';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors, useConfirmEmail } from '@/features/auth/accountActions';
import { errorMessage } from '@/i18n/errorMessage';

/** Page opened by the link of the confirmation email, at `/confirm-email#token=…`. */
export function ConfirmEmailPage() {
  const { t } = useTranslation();
  const { hash, pathname } = useLocation();
  const navigate = useNavigate();
  const confirm = useConfirmEmail();
  const [token] = useState(() => new URLSearchParams(hash.slice(1)).get('token'));
  const [password, setPassword] = useState('');
  const passwordField = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const refusal = confirm.error
    ? credentialsErrors(confirm.error)
    : ({} as ReturnType<typeof credentialsErrors>);
  const errorCode = token ? refusal.form : 'auth.invalid_confirmation_token';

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
      <AuthPage isOpenToUsers title={t('confirmEmail.title.done')}>
        <AuthNotice icon={Check} color="pistache">
          <Text>{t('confirmEmail.message.done')}</Text>
          <Link href="/login">{t('login.title.default')}</Link>
        </AuthNotice>
      </AuthPage>
    );
  }

  return (
    <AuthPage isOpenToUsers title={t('confirmEmail.title.default')}>
      {errorCode && <FormMessage>{errorMessage(t, errorCode)}</FormMessage>}
      {token && (
        <form className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
          <Text>{t('confirmEmail.message.default')}</Text>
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
            isFullWidth
            label={t('confirmEmail.submit.default')}
            isPending={confirm.isPending}
            pendingLabel={t('confirmEmail.submit.pending')}
          />
        </form>
      )}
    </AuthPage>
  );
}

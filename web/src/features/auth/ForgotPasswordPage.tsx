import { Button, FormMessage, Link, Text, TextField } from '@area/ui';
import { Mail } from 'lucide-react';
import { type FormEvent, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AuthNotice } from '@/features/auth/AuthNotice';
import { AuthPage } from '@/features/auth/AuthPage';
import { credentialsErrors } from '@/features/auth/accountActions';
import { useRequestPasswordReset } from '@/features/auth/passwordReset';
import { errorMessage } from '@/i18n/errorMessage';

/** Page that asks for a reset link, at `/forgot-password`. */
export function ForgotPasswordPage() {
  const { t } = useTranslation();
  const request = useRequestPasswordReset();
  const [email, setEmail] = useState('');
  const [isMissing, setMissing] = useState(false);
  const emailField = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const refusal = request.error ? credentialsErrors(request.error) : {};
  const emailError = isMissing ? 'validation.required' : refusal.email;

  const submit = (event: FormEvent) => {
    event.preventDefault();
    setMissing(!email);
    if (!email) {
      emailField.current?.focus();
      return;
    }
    request.mutate(email, { onError: () => emailField.current?.focus() });
  };

  if (request.isSuccess) {
    return (
      <AuthPage isOpenToUsers title={t('emailSent.title.default')}>
        <AuthNotice icon={Mail} color="curacao">
          <Text>{t('forgotPassword.sent.default', { email: request.variables })}</Text>
          <Link href="/login">{t('login.title.default')}</Link>
        </AuthNotice>
      </AuthPage>
    );
  }

  return (
    <AuthPage isOpenToUsers title={t('forgotPassword.title.default')}>
      {refusal.form && <FormMessage>{errorMessage(t, refusal.form)}</FormMessage>}
      <form className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
        <Text>{t('forgotPassword.message.default')}</Text>
        <TextField
          inputRef={emailField}
          type="email"
          autoComplete="username"
          isRequired
          label={t('fields.email.default')}
          value={email}
          onChange={setEmail}
          error={emailError && errorMessage(t, emailError, 'email')}
        />
        <Button
          type="submit"
          isFullWidth
          label={t('forgotPassword.submit.default')}
          isPending={request.isPending}
          pendingLabel={t('forgotPassword.submit.pending')}
        />
      </form>
      <Link href="/login">{t('forgotPassword.back.default')}</Link>
    </AuthPage>
  );
}

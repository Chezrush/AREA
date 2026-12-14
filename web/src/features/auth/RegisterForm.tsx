import { useTranslation } from 'react-i18next';
import { CredentialsForm, type SubmitCredentials } from '@/features/auth/CredentialsForm';

interface RegisterFormProps {
  onSubmit: SubmitCredentials;
}

/** Form to create an account with an email and a password. */
export function RegisterForm({ onSubmit }: RegisterFormProps) {
  const { t } = useTranslation();

  return (
    <CredentialsForm
      submitLabel={t('register.submit.default')}
      pendingLabel={t('register.submit.pending')}
      passwordAutoComplete="new-password"
      passwordHint={t('fields.password.hint')}
      onSubmit={onSubmit}
    />
  );
}

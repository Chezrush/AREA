import { useTranslation } from 'react-i18next';
import { CredentialsForm, type SubmitCredentials } from '@/features/auth/CredentialsForm';

interface LoginFormProps {
  onSubmit: SubmitCredentials;
  hasInitialFocus?: boolean;
  isLocked?: boolean;
  onEmailChange?: (() => void) | undefined;
}

/** Form to log in with an email and a password. */
export function LoginForm({
  onSubmit,
  hasInitialFocus = false,
  isLocked = false,
  onEmailChange,
}: LoginFormProps) {
  const { t } = useTranslation();

  return (
    <CredentialsForm
      submitLabel={t('login.submit.default')}
      pendingLabel={t('login.submit.pending')}
      passwordAutoComplete="current-password"
      hasInitialFocus={hasInitialFocus}
      isLocked={isLocked}
      onEmailChange={onEmailChange}
      onSubmit={onSubmit}
    />
  );
}

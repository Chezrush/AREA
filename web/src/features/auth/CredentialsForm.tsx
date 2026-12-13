import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { z } from 'zod';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import styles from '@/features/auth/CredentialsForm.module.css';
import { errorMessage } from '@/i18n/errorMessage';

// Zod compiles its schemas with new Function(), which the Content-Security-Policy refuses.
z.config({ jitless: true });

const credentialsSchema = z.object({
  email: z.string().min(1, 'validation.required'),
  password: z.string().min(1, 'validation.required'),
});

/** What the user typed. */
export type Credentials = z.infer<typeof credentialsSchema>;

/** Error codes of the API, for each field and for the whole form. */
export interface CredentialsErrors {
  email?: string;
  password?: string;
  form?: string;
}

/** Sends the form. Resolves with the errors to show, if any, and never rejects. */
export type SubmitCredentials = (
  credentials: Credentials,
) => Promise<CredentialsErrors | undefined>;

interface CredentialsFormProps {
  submitLabel: string;
  pendingLabel: string;
  passwordAutoComplete: 'current-password' | 'new-password';
  passwordHint?: string;
  onSubmit: SubmitCredentials;
}

/** Email and password form, shared by the login and the registration. */
export function CredentialsForm({
  submitLabel,
  pendingLabel,
  passwordAutoComplete,
  passwordHint,
  onSubmit,
}: CredentialsFormProps) {
  const { t } = useTranslation();
  const { control, formState, handleSubmit, setError } = useForm({
    resolver: zodResolver(credentialsSchema),
    defaultValues: { email: '', password: '' },
  });
  const formError = formState.errors.root?.message;

  const submit = handleSubmit(async (credentials) => {
    const errors = await onSubmit(credentials);
    if (errors?.form) setError('root', { message: errors.form });
    // In reverse order, so that focus ends on the first invalid field.
    if (errors?.password) {
      setError('password', { message: errors.password }, { shouldFocus: true });
    }
    if (errors?.email) setError('email', { message: errors.email }, { shouldFocus: true });
  });

  return (
    <form className={styles.form} noValidate onSubmit={submit}>
      {formError && <Alert>{errorMessage(t, formError)}</Alert>}
      <Controller
        control={control}
        name="email"
        render={({ field: { ref, ...field }, fieldState }) => (
          <TextField
            {...field}
            inputRef={ref}
            type="email"
            autoComplete="username"
            isRequired
            label={t('fields.email.default')}
            error={fieldState.error?.message && errorMessage(t, fieldState.error.message, 'email')}
          />
        )}
      />
      <Controller
        control={control}
        name="password"
        render={({ field: { ref, ...field }, fieldState }) => (
          <TextField
            {...field}
            inputRef={ref}
            type="password"
            autoComplete={passwordAutoComplete}
            isRequired
            label={t('fields.password.default')}
            description={passwordHint}
            error={
              fieldState.error?.message && errorMessage(t, fieldState.error.message, 'password')
            }
          />
        )}
      />
      <Button type="submit" isPending={formState.isSubmitting} pendingLabel={pendingLabel}>
        {submitLabel}
      </Button>
    </form>
  );
}

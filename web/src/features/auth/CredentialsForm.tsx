import { Button, FormMessage, TextField } from '@area/ui';
import { zodResolver } from '@hookform/resolvers/zod';
import { useEffect } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { z } from 'zod';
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
  /** Seconds before another attempt is accepted. */
  retryAfter?: number;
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
  /** Focuses the first field: for a form that replaces what had the focus. */
  hasInitialFocus?: boolean;
  /** Turns the submit button off, while a limit refuses every attempt. */
  isLocked?: boolean;
  onEmailChange?: (() => void) | undefined;
  onSubmit: SubmitCredentials;
}

/** Email and password form, shared by the login and the registration. */
export function CredentialsForm({
  submitLabel,
  pendingLabel,
  passwordAutoComplete,
  passwordHint,
  hasInitialFocus = false,
  isLocked = false,
  onEmailChange,
  onSubmit,
}: CredentialsFormProps) {
  const { t } = useTranslation();
  const { control, formState, handleSubmit, setError, setFocus } = useForm({
    resolver: zodResolver(credentialsSchema),
    defaultValues: { email: '', password: '' },
  });
  const formError = formState.errors.root?.message;

  useEffect(() => {
    if (hasInitialFocus) setFocus('email');
  }, [hasInitialFocus, setFocus]);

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
    <form className="flex flex-col gap-[18px]" noValidate onSubmit={submit}>
      {formError && <FormMessage>{errorMessage(t, formError)}</FormMessage>}
      <Controller
        control={control}
        name="email"
        render={({ field: { ref, ...field }, fieldState }) => (
          <TextField
            {...field}
            onChange={(email) => {
              field.onChange(email);
              onEmailChange?.();
            }}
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
            hint={passwordHint}
            error={
              fieldState.error?.message && errorMessage(t, fieldState.error.message, 'password')
            }
          />
        )}
      />
      <Button
        type="submit"
        isFullWidth
        label={submitLabel}
        isPending={formState.isSubmitting}
        pendingLabel={pendingLabel}
        isDisabled={isLocked}
      />
    </form>
  );
}

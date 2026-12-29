import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { StyleSheet, View } from 'react-native';
import { z } from 'zod';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import type { Credentials, CredentialsErrors } from './auth';

const credentialsSchema = z.object({
  email: z.string().trim().min(1, 'validation.required'),
  password: z.string().min(1, 'validation.required'),
});

/** Sends the form. Resolves with the errors to show, if any, and never rejects. */
export type SubmitCredentials = (
  credentials: Credentials,
) => Promise<CredentialsErrors | undefined>;

/** Props of {@link CredentialsForm}. */
export interface CredentialsFormProps {
  submitLabel: string;
  pendingLabel: string;
  /** The login asks for the saved password, the registration for a new one. */
  passwordAutoComplete: 'current-password' | 'new-password';
  passwordHint?: string;
  /** Turns the submit off, while a limit refuses every attempt. */
  isLocked?: boolean;
  onEmailChange?: () => void;
  onSubmit: SubmitCredentials;
}

/** Email and password form, shared by the login and the registration, as on the web client. */
export function CredentialsForm({
  submitLabel,
  pendingLabel,
  passwordAutoComplete,
  passwordHint,
  isLocked = false,
  onEmailChange,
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
    if (errors?.password) setError('password', { message: errors.password });
    if (errors?.email) setError('email', { message: errors.email });
  });

  return (
    <View style={styles.form}>
      {formError ? <Alert>{errorMessage(t, formError)}</Alert> : null}
      <Controller
        control={control}
        name="email"
        render={({ field, fieldState }) => (
          <TextField
            label={t('fields.email.default')}
            value={field.value}
            onChangeText={(email) => {
              field.onChange(email);
              onEmailChange?.();
            }}
            keyboardType="email-address"
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="email"
            textContentType="username"
            returnKeyType="next"
            error={fieldState.error?.message && errorMessage(t, fieldState.error.message, 'email')}
          />
        )}
      />
      <Controller
        control={control}
        name="password"
        render={({ field, fieldState }) => (
          <TextField
            label={t('fields.password.default')}
            description={passwordHint}
            value={field.value}
            onChangeText={field.onChange}
            onSubmitEditing={() => {
              if (!isLocked) void submit();
            }}
            secureTextEntry
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete={
              passwordAutoComplete === 'new-password' ? 'new-password' : 'current-password'
            }
            textContentType={passwordAutoComplete === 'new-password' ? 'newPassword' : 'password'}
            returnKeyType="go"
            error={
              fieldState.error?.message && errorMessage(t, fieldState.error.message, 'password')
            }
          />
        )}
      />
      <Button
        onPress={() => void submit()}
        isPending={formState.isSubmitting}
        pendingLabel={pendingLabel}
        disabled={isLocked}
      >
        {submitLabel}
      </Button>
    </View>
  );
}

const styles = StyleSheet.create({ form: { gap: tokens.space4 } });

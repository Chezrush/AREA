import { Button, FormMessage, TextField, ToolButton } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { zodResolver } from '@hookform/resolvers/zod';
import { AtSign, Eye, EyeOff, Lock } from 'lucide-react-native';
import { useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';
import { z } from 'zod';

import { errorMessage } from '@/i18n/errorMessage';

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
  const [isShown, setShown] = useState(false);
  const formError = formState.errors.root?.message;

  const submit = handleSubmit(async (credentials) => {
    const errors = await onSubmit(credentials);
    if (errors?.form) setError('root', { message: errors.form });
    if (errors?.password) setError('password', { message: errors.password });
    if (errors?.email) setError('email', { message: errors.email });
  });

  /** The error to show under a field, if any. */
  const fieldError = (name: 'email' | 'password', code: string | undefined) =>
    code ? { error: errorMessage(t, code, name) } : {};

  return (
    <View style={{ gap: space['4'] }}>
      {formError ? <FormMessage>{errorMessage(t, formError)}</FormMessage> : null}
      <Controller
        control={control}
        name="email"
        render={({ field, fieldState }) => (
          <TextField
            label={t('fields.email.default')}
            type="email"
            icon={AtSign}
            // The name password managers save an account under, on both platforms.
            autoComplete="username"
            value={field.value}
            onChange={(email) => {
              field.onChange(email);
              onEmailChange?.();
            }}
            returnKey="next"
            {...fieldError('email', fieldState.error?.message)}
          />
        )}
      />
      <Controller
        control={control}
        name="password"
        render={({ field, fieldState }) => (
          <TextField
            label={t('fields.password.default')}
            type={isShown ? 'text' : 'password'}
            icon={Lock}
            autoComplete={passwordAutoComplete}
            {...(passwordHint !== undefined && { hint: passwordHint })}
            value={field.value}
            onChange={field.onChange}
            onSubmit={() => {
              if (!isLocked) void submit();
            }}
            returnKey="go"
            action={
              <ToolButton
                icon={isShown ? EyeOff : Eye}
                aria-label={t(isShown ? 'fields.password.hide' : 'fields.password.show')}
                onPress={() => setShown(!isShown)}
              />
            }
            {...fieldError('password', fieldState.error?.message)}
          />
        )}
      />
      <Button
        label={submitLabel}
        isFullWidth
        isDisabled={isLocked}
        isPending={formState.isSubmitting}
        pendingLabel={pendingLabel}
        onPress={() => void submit()}
      />
    </View>
  );
}

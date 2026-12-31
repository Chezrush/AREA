import { AppBar, Button, FormMessage, ScreenTitle, TextField } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import { AtSign } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { Screen } from '@/components/Screen';
import { errorMessage } from '@/i18n/errorMessage';

import type { CredentialsErrors } from './auth';
import { requestPasswordReset } from './passwordReset';
import { useSession } from './SessionProvider';

/** Asks for a reset link by email. */
export function ForgotPasswordScreen() {
  const { t, i18n } = useTranslation();
  const router = useRouter();
  const { api } = useSession();
  const [email, setEmail] = useState('');
  const [errors, setErrors] = useState<CredentialsErrors>({});
  const [sentTo, setSentTo] = useState<string>();
  const [isPending, setPending] = useState(false);

  const submit = async () => {
    if (isPending) return;
    const address = email.trim();
    if (!address) {
      setErrors({ email: 'validation.required' });
      return;
    }
    setErrors({});
    setPending(true);
    const result = api
      ? await requestPasswordReset(api, address, i18n.language)
      : { ok: false as const, errors: { form: 'unknown.default' } };
    setPending(false);
    if (result.ok) setSentTo(address);
    else setErrors(result.errors);
  };

  return (
    <Screen>
      <AppBar
        onBack={() => router.dismissTo('/login')}
        backLabel={t('forgotPassword.back.default')}
      />
      <ScreenTitle size="sm">{t('forgotPassword.title.default')}</ScreenTitle>
      {sentTo ? (
        <>
          <FormMessage kind="success">
            {t('forgotPassword.sent.default', { email: sentTo })}
          </FormMessage>
          <Button
            label={t('forgotPassword.haveLink.default')}
            isFullWidth
            onPress={() => router.push('/reset-password')}
          />
        </>
      ) : (
        <View style={{ gap: space['4'] }}>
          {errors.form ? <FormMessage>{errorMessage(t, errors.form)}</FormMessage> : null}
          <TextField
            label={t('fields.email.default')}
            hint={t('forgotPassword.message.default')}
            type="email"
            icon={AtSign}
            // The name password managers save an account under, on both platforms.
            autoComplete="username"
            value={email}
            onChange={setEmail}
            onSubmit={() => void submit()}
            returnKey="send"
            {...(errors.email && { error: errorMessage(t, errors.email, 'email') })}
          />
          <Button
            label={t('forgotPassword.submit.default')}
            isFullWidth
            isPending={isPending}
            pendingLabel={t('forgotPassword.submit.pending')}
            onPress={() => void submit()}
          />
        </View>
      )}
    </Screen>
  );
}

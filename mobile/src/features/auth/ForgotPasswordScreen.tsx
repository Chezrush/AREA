import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ScrollView, StyleSheet, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { Notice } from '@/components/Notice';
import { TextField } from '@/components/TextField';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import type { CredentialsErrors } from './auth';
import { TextLink } from './LoginScreen';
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
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('forgotPassword.title.default') }} />
      {sentTo ? (
        <>
          <Notice>{t('forgotPassword.sent.default', { email: sentTo })}</Notice>
          <Button onPress={() => router.push('/reset-password')}>
            {t('forgotPassword.haveLink.default')}
          </Button>
        </>
      ) : (
        <View style={styles.form}>
          {errors.form ? <Alert>{errorMessage(t, errors.form)}</Alert> : null}
          <TextField
            label={t('fields.email.default')}
            description={t('forgotPassword.message.default')}
            value={email}
            onChangeText={setEmail}
            onSubmitEditing={() => void submit()}
            keyboardType="email-address"
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="email"
            textContentType="username"
            returnKeyType="send"
            error={errors.email && errorMessage(t, errors.email, 'email')}
          />
          <Button
            onPress={() => void submit()}
            isPending={isPending}
            pendingLabel={t('forgotPassword.submit.pending')}
          >
            {t('forgotPassword.submit.default')}
          </Button>
        </View>
      )}
      <TextLink onPress={() => router.dismissTo('/login')}>
        {t('forgotPassword.back.default')}
      </TextLink>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flexGrow: 1,
    gap: tokens.space4,
    padding: tokens.space4,
    backgroundColor: tokens.colorBackground,
  },
  form: { gap: tokens.space4 },
});

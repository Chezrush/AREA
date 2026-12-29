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
import { resetPassword, resetTokenOf } from './passwordReset';
import { useSession } from './SessionProvider';

const DEAD_LINK = 'auth.invalid_reset_token';

/**
 * Chooses a new password with the link of the email, pasted here: that link opens the web client,
 * which the user can also use.
 */
export function ResetPasswordScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { api } = useSession();
  const [link, setLink] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<CredentialsErrors & { link?: string }>({});
  const [isDone, setDone] = useState(false);
  const [isPending, setPending] = useState(false);
  const isDead = errors.form === DEAD_LINK;

  const submit = async () => {
    if (isPending) return;
    const token = resetTokenOf(link);
    if (!token) {
      setErrors({ link: link.trim() ? 'validation.format' : 'validation.required' });
      return;
    }
    setErrors({});
    setPending(true);
    const result = api
      ? await resetPassword(api, token, password)
      : { ok: false as const, errors: { form: 'unknown.default' } };
    setPending(false);
    if (result.ok) setDone(true);
    else setErrors(result.errors);
  };

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('resetPassword.title.default') }} />
      {isDone ? (
        <>
          <Notice>{t('resetPassword.done.default')}</Notice>
          <Button onPress={() => router.dismissTo('/login')}>{t('login.submit.default')}</Button>
        </>
      ) : (
        <View style={styles.form}>
          {errors.form ? <Alert>{errorMessage(t, errors.form)}</Alert> : null}
          {isDead ? (
            <TextLink onPress={() => router.dismissTo('/forgot-password')}>
              {t('resetPassword.again.default')}
            </TextLink>
          ) : null}
          <TextField
            label={t('resetPassword.link.label')}
            description={t('resetPassword.link.hint')}
            value={link}
            onChangeText={setLink}
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="off"
            returnKeyType="next"
            error={errors.link && errorMessage(t, errors.link)}
          />
          <TextField
            label={t('resetPassword.password.label')}
            description={t('fields.password.hint')}
            value={password}
            onChangeText={setPassword}
            onSubmitEditing={() => void submit()}
            secureTextEntry
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="new-password"
            textContentType="newPassword"
            returnKeyType="go"
            error={errors.password && errorMessage(t, errors.password, 'password')}
          />
          <Button
            onPress={() => void submit()}
            isPending={isPending}
            pendingLabel={t('resetPassword.submit.pending')}
          >
            {t('resetPassword.submit.default')}
          </Button>
        </View>
      )}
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

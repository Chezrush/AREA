import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { Button } from '@/components/Button';
import { tokens } from '@/theme/tokens';

import { register } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { TextLink } from './LoginScreen';
import { useSession } from './SessionProvider';

/** Account creation; the account is usable once the link sent by email is opened. */
export function RegisterScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { api } = useSession();
  const [registeredEmail, setRegisteredEmail] = useState<string | null>(null);
  const toLogin = () => (router.canGoBack() ? router.back() : router.replace('/login'));

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('register.title.default') }} />
      {registeredEmail ? (
        <>
          <View accessible accessibilityLiveRegion="polite" style={styles.done}>
            <Text style={styles.doneText}>
              {t('register.done.default', { email: registeredEmail })}
            </Text>
          </View>
          <Button onPress={toLogin}>{t('login.submit.default')}</Button>
        </>
      ) : (
        <>
          <CredentialsForm
            submitLabel={t('register.submit.default')}
            pendingLabel={t('register.submit.pending')}
            passwordAutoComplete="new-password"
            passwordHint={t('fields.password.hint')}
            onSubmit={async (credentials) => {
              if (!api) {
                return { form: 'unknown.default' };
              }
              const result = await register(api, credentials);
              if (!result.ok) {
                return result.errors;
              }
              setRegisteredEmail(credentials.email.trim());
              return undefined;
            }}
          />
          <TextLink onPress={toLogin}>{t('register.toLogin.default')}</TextLink>
        </>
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
  done: {
    padding: tokens.space3,
    borderWidth: 2,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusSm,
  },
  doneText: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

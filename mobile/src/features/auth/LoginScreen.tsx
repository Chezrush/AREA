import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, ScrollView, StyleSheet, Text } from 'react-native';

import { Alert } from '@/components/Alert';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { login } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { useSession } from './SessionProvider';

/** Login with an email and a password; the session token goes to secure storage. */
export function LoginScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const session = useSession();

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('login.title.default') }} />
      {session.endedBecause ? <Alert>{errorMessage(t, session.endedBecause)}</Alert> : null}
      <CredentialsForm
        submitLabel={t('login.submit.default')}
        pendingLabel={t('login.submit.pending')}
        passwordAutoComplete="current-password"
        onSubmit={async (credentials) => {
          if (!session.api) {
            return { form: 'unknown.default' };
          }
          const result = await login(session.api, credentials);
          if (!result.ok) {
            return result.errors;
          }
          await session.signIn(result.token);
          return undefined;
        }}
      />
      <TextLink onPress={() => router.push('/register')}>{t('login.toRegister.default')}</TextLink>
    </ScrollView>
  );
}

/** Secondary action shown as a link, still at least 48 dp high. */
export function TextLink({ children, onPress }: { children: string; onPress: () => void }) {
  return (
    <Pressable accessibilityRole="link" onPress={onPress} style={styles.link}>
      <Text style={styles.linkText}>{children}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  screen: {
    flexGrow: 1,
    gap: tokens.space4,
    padding: tokens.space4,
    backgroundColor: tokens.colorBackground,
  },
  link: { minHeight: tokens.targetMin, justifyContent: 'center', alignItems: 'center' },
  linkText: {
    color: tokens.colorPrimary,
    fontSize: tokens.fontSizeMd,
    textDecorationLine: 'underline',
  },
});

import { FormMessage, Link } from '@area/ui-native';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';

import { Screen } from '@/components/Screen';
import { errorMessage } from '@/i18n/errorMessage';

import { login } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { useSession } from './SessionProvider';

/** Login with an email and a password; the session token goes to secure storage. */
export function LoginScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const session = useSession();

  return (
    <Screen>
      <Stack.Screen options={{ title: t('login.title.default') }} />
      {session.endedBecause ? (
        <FormMessage>{errorMessage(t, session.endedBecause)}</FormMessage>
      ) : null}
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
      <Link href="/register" onPress={() => router.push('/register')}>
        {t('login.toRegister.default')}
      </Link>
    </Screen>
  );
}

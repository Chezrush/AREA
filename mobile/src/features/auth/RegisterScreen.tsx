import { Button, FormMessage, Link } from '@area/ui-native';
import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { Screen } from '@/components/Screen';

import { register } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { useSession } from './SessionProvider';

/** Account creation; the account is usable once the link sent by email is opened. */
export function RegisterScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { api } = useSession();
  const [registeredEmail, setRegisteredEmail] = useState<string | null>(null);
  const toLogin = () => (router.canGoBack() ? router.back() : router.replace('/login'));

  return (
    <Screen>
      <Stack.Screen options={{ title: t('register.title.default') }} />
      {registeredEmail ? (
        <>
          <FormMessage kind="success">
            {t('register.done.default', { email: registeredEmail })}
          </FormMessage>
          <Button label={t('login.submit.default')} isFullWidth onPress={toLogin} />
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
          <Link href="/login" onPress={toLogin}>
            {t('register.toLogin.default')}
          </Link>
        </>
      )}
    </Screen>
  );
}

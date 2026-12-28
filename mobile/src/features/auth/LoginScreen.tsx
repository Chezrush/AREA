import { Button, FormMessage, Link, Logo, ScreenTitle, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import { Server } from 'lucide-react-native';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { Screen } from '@/components/Screen';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';

import { login } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { useSession } from './SessionProvider';

/** Login with an email and a password; the session token goes to secure storage. */
export function LoginScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const session = useSession();
  const { address } = useServerAddress();

  return (
    <Screen>
      <View
        style={{
          flexDirection: 'row',
          flexWrap: 'wrap',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: space['3'],
          minHeight: 48,
        }}
      >
        <Logo />
        <Button
          label={address?.replace(/^https?:\/\//, '') ?? t('server.address.label')}
          icon={Server}
          variant="soft"
          size="sm"
          accessibilityHint={t('settings.changeServer.default')}
          onPress={() => router.push('/server')}
        />
      </View>
      <View style={{ marginTop: space['5'], marginBottom: space['2'] }}>
        <ScreenTitle>{t('login.title.default')}</ScreenTitle>
      </View>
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
      {/* On its own line, the link is a target of full height. */}
      <View style={{ alignItems: 'center', marginTop: space['4'] }}>
        <Text variant="strong">{t('login.noAccount.default')}</Text>
        <View>
          <Link href="/register" onPress={() => router.push('/register')}>
            {t('login.toRegister.default')}
          </Link>
        </View>
      </View>
    </Screen>
  );
}

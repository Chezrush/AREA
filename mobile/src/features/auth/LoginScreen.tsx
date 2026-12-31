import { AppBar, Button, FormMessage, Link, Logo, ScreenTitle, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import { Server } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { Screen } from '@/components/Screen';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';

import { type Challenge, login, secondStep } from './auth';
import { CredentialsForm } from './CredentialsForm';
import { SecondStepForm } from './SecondStepForm';
import { useSession } from './SessionProvider';

/**
 * Login with an email and a password, then the second step of an account that has one; the session
 * token goes to secure storage.
 */
export function LoginScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const session = useSession();
  const { address } = useServerAddress();
  const [challenge, setChallenge] = useState<Challenge>();
  const [isExpired, setExpired] = useState(false);
  // A staff account without its authenticator application: no screen sets it up yet.
  const [isEnrolmentRequired, setEnrolmentRequired] = useState(false);

  if (challenge) {
    return (
      <Screen>
        <AppBar
          onBack={() => setChallenge(undefined)}
          backLabel={t('login.secondStep.back.default')}
        />
        <ScreenTitle size="sm">{t('login.secondStep.title.default')}</ScreenTitle>
        <SecondStepForm
          challenge={challenge}
          onBack={() => setChallenge(undefined)}
          onSubmit={async (method, code) => {
            if (!session.api) {
              return 'unknown.default';
            }
            const result = await secondStep(session.api, {
              challenge: challenge.challenge,
              method,
              code,
            });
            if (result.ok) {
              await session.signIn(result.token);
            } else if (result.code === 'auth.challenge_expired') {
              setExpired(true);
              setChallenge(undefined);
            } else {
              return result.code;
            }
            return undefined;
          }}
        />
      </Screen>
    );
  }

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
      {isExpired ? <FormMessage>{errorMessage(t, 'auth.challenge_expired')}</FormMessage> : null}
      {isEnrolmentRequired ? <FormMessage>{t('login.staffEnrolment.default')}</FormMessage> : null}
      <CredentialsForm
        submitLabel={t('login.submit.default')}
        pendingLabel={t('login.submit.pending')}
        passwordAutoComplete="current-password"
        onSubmit={async (credentials) => {
          if (!session.api) {
            return { form: 'unknown.default' };
          }
          setExpired(false);
          setEnrolmentRequired(false);
          const result = await login(session.api, credentials);
          if (!result.ok) {
            return result.errors;
          }
          if ('challenge' in result && result.challenge.enrolmentRequired) {
            setEnrolmentRequired(true);
          } else if ('challenge' in result) {
            setChallenge(result.challenge);
          } else {
            await session.signIn(result.token);
          }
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

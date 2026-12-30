import { AppBar, Button, FormMessage, Link, Logo, ScreenTitle, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useFocusEffect, useRouter } from 'expo-router';
import { Server } from 'lucide-react-native';
import { useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { Screen } from '@/components/Screen';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';

import {
  type Challenge,
  login,
  type SecondStepResult,
  secondStep,
  secondStepPasskeyOptions,
} from './auth';
import { CredentialsForm } from './CredentialsForm';
import { LockedNotice } from './LockedNotice';
import { askPasskey, canUsePasskeys, PasskeyError, passkeyDomain } from './passkey';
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
  const [lockedUntil, setLockedUntil] = useState<number>();
  const unlock = useCallback(() => setLockedUntil(undefined), []);
  // This screen stays mounted under the reset screens: a new password may have lifted the limit, so
  // coming back gives the button back. The server refuses again if it still has to.
  useFocusEffect(unlock);

  if (challenge) {
    /** Opens the session, or says why not; an expired challenge goes back to the password. */
    const answer = async (result: SecondStepResult) => {
      if (result.ok) {
        await session.signIn(result.token);
      } else if (result.code === 'auth.challenge_expired') {
        setExpired(true);
        setChallenge(undefined);
      } else {
        return result.code;
      }
      return undefined;
    };

    return (
      <Screen>
        <AppBar
          onBack={() => setChallenge(undefined)}
          backLabel={t('login.secondStep.back.default')}
        />
        <ScreenTitle size="sm">{t('login.secondStep.title.default')}</ScreenTitle>
        <SecondStepForm
          challenge={challenge}
          canUsePasskey={canUsePasskeys() && passkeyDomain(address) !== null}
          onBack={() => setChallenge(undefined)}
          onSubmit={async (method, code) => {
            if (!session.api) return 'unknown.default';
            return answer(
              await secondStep(session.api, { challenge: challenge.challenge, method, code }),
            );
          }}
          onPasskey={async (signal) => {
            const { api } = session;
            if (!api) return 'unknown.default';
            const options = await secondStepPasskeyOptions(api, challenge.challenge);
            if (signal.aborted) return undefined;
            if (!options.ok) return answer(options);
            let credential: Record<string, unknown>;
            try {
              credential = await askPasskey(address, options.publicKey);
            } catch (error) {
              return error instanceof PasskeyError ? error.code : 'unknown.default';
            }
            if (signal.aborted) return undefined;
            const proof = {
              challenge: challenge.challenge,
              method: 'passkey' as const,
              credential,
            };
            const result = await secondStep(api, proof);
            // Left while the server answered: the user did not sign in.
            if (signal.aborted) return undefined;
            return answer(result);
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
      {lockedUntil === undefined ? null : <LockedNotice until={lockedUntil} onOver={unlock} />}
      <CredentialsForm
        submitLabel={t('login.submit.default')}
        pendingLabel={t('login.submit.pending')}
        passwordAutoComplete="current-password"
        isLocked={lockedUntil !== undefined}
        // Another address has its own limit.
        onEmailChange={unlock}
        onSubmit={async (credentials) => {
          if (!session.api) {
            return { form: 'unknown.default' };
          }
          setExpired(false);
          setEnrolmentRequired(false);
          const result = await login(session.api, credentials);
          if (!result.ok) {
            const { retryAfter } = result.errors;
            if (!retryAfter) return result.errors;
            // The notice says it all: no second message on the form.
            setLockedUntil(Date.now() + retryAfter * 1000);
            return undefined;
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
      {/* On their own lines, the links are targets of full height. */}
      <View style={{ alignItems: 'center' }}>
        <Link href="/forgot-password" onPress={() => router.push('/forgot-password')}>
          {t('login.forgot.default')}
        </Link>
      </View>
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

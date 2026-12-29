import { Stack, useFocusEffect, useRouter } from 'expo-router';
import { useCallback, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, ScrollView, StyleSheet, Text } from 'react-native';

import { Alert } from '@/components/Alert';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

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
      <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
        <Stack.Screen options={{ title: t('login.secondStep.title.default') }} />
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
      </ScrollView>
    );
  }

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('login.title.default') }} />
      {session.endedBecause ? <Alert>{errorMessage(t, session.endedBecause)}</Alert> : null}
      {isExpired ? <Alert>{errorMessage(t, 'auth.challenge_expired')}</Alert> : null}
      {isEnrolmentRequired ? <Alert>{t('login.staffEnrolment.default')}</Alert> : null}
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
      <TextLink onPress={() => router.push('/forgot-password')}>
        {t('login.forgot.default')}
      </TextLink>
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

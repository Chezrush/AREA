import type { Schema } from '@area/api-client';
import { Button, FormMessage, Text, TextField } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { KeyRound } from 'lucide-react-native';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, BackHandler, View } from 'react-native';

import { errorMessage } from '@/i18n/errorMessage';

import type { Challenge } from './auth';
import { cancelPasskey } from './passkey';

type Method = Schema<'SecondStepMethod'>;

/** In the order of preference. */
const METHODS: Method[] = ['totp', 'passkey', 'recovery_code'];

/** Props of {@link SecondStepForm}. */
export interface SecondStepFormProps {
  challenge: Challenge;
  /** Whether this phone and this server can use passkeys. */
  canUsePasskey: boolean;
  /** Sends the code. Resolves with the error code to show, if any, and never rejects. */
  onSubmit: (method: Exclude<Method, 'passkey'>, code: string) => Promise<string | undefined>;
  /**
   * Asks the phone for a passkey and sends its answer. Nothing may be sent once `signal` is aborted.
   * Resolves with the error code to show, if any, and never rejects.
   */
  onPasskey: (signal: AbortSignal) => Promise<string | undefined>;
  onBack: () => void;
}

/** Asks for a code of the authenticator application, a passkey or a recovery code. */
export function SecondStepForm({
  challenge,
  canUsePasskey,
  onSubmit,
  onPasskey,
  onBack,
}: SecondStepFormProps) {
  const { t } = useTranslation();
  // A phone or a server without passkeys is not offered what it cannot do.
  const offered = METHODS.filter(
    (name) => challenge.methods.includes(name) && (name !== 'passkey' || canUsePasskey),
  );
  const isPasskeyHidden = !canUsePasskey && challenge.methods.includes('passkey');
  const [method, setMethod] = useState<Method>(offered[0] ?? 'recovery_code');
  const [code, setCode] = useState('');
  const [error, setError] = useState<string>();
  const [isPending, setPending] = useState(false);
  const request = useRef<AbortController>(null);

  // The screen stays: a screen reader has to be told that its content changed.
  useEffect(
    () => AccessibilityInfo.announceForAccessibility(t('login.secondStep.title.default')),
    [t],
  );

  // A passkey request left behind, by leaving the screen or changing method, must not sign in later.
  const abandon = useCallback(() => {
    if (!request.current) return;
    request.current.abort();
    request.current = null;
    cancelPasskey();
    setPending(false);
  }, []);
  useEffect(() => abandon, [abandon]);

  // The Android back button returns to the password instead of leaving the screen.
  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      onBack();
      return true;
    });
    return () => subscription.remove();
  }, [onBack]);

  const submit = async () => {
    if (isPending) return;
    if (method !== 'passkey' && !code.trim()) {
      setError('validation.required');
      return;
    }
    setError(undefined);
    setPending(true);
    const controller = method === 'passkey' ? new AbortController() : null;
    request.current = controller;
    let refusal: string | undefined;
    try {
      refusal =
        method === 'passkey'
          ? await onPasskey((controller as AbortController).signal)
          : await onSubmit(method, code);
    } catch {
      // The session could not be saved on the phone.
      refusal = 'unknown.default';
    }
    if (controller?.signal.aborted) return;
    request.current = null;
    setError(refusal);
    setPending(false);
  };

  // A refused passkey is not a wrong code.
  const message =
    error &&
    (method === 'passkey' && error === 'auth.invalid_second_step'
      ? t('login.secondStep.passkey.refused')
      : errorMessage(t, error));

  return (
    <View style={{ gap: space['4'] }}>
      {isPasskeyHidden ? (
        <FormMessage>
          {t(
            offered.length === 0
              ? 'login.secondStep.passkey.unsupportedOnly'
              : 'login.secondStep.passkey.unsupported',
          )}
        </FormMessage>
      ) : null}
      {offered.length === 0 ? null : (
        <>
          {method === 'passkey' ? (
            <>
              <Text>{t('login.secondStep.passkey.hint')}</Text>
              {message ? <FormMessage>{message}</FormMessage> : null}
            </>
          ) : (
            <TextField
              autoFocus
              label={t(`login.secondStep.${method}.label`)}
              hint={t(`login.secondStep.${method}.hint`)}
              type={method === 'totp' ? 'number' : 'text'}
              autoCapitalize={method === 'totp' ? 'none' : 'characters'}
              autoComplete={method === 'totp' ? 'one-time-code' : 'off'}
              value={code}
              onChange={setCode}
              onSubmit={() => void submit()}
              returnKey="go"
              {...(message && { error: message })}
            />
          )}
          <Button
            label={t(
              method === 'passkey'
                ? 'login.secondStep.passkey.use'
                : 'login.secondStep.submit.default',
            )}
            {...(method === 'passkey' && { icon: KeyRound })}
            isFullWidth
            isPending={isPending}
            pendingLabel={t(
              method === 'passkey'
                ? 'login.secondStep.passkey.pending'
                : 'login.secondStep.submit.pending',
            )}
            onPress={() => void submit()}
          />
        </>
      )}
      {offered
        .filter((other) => other !== method)
        .map((other) => (
          <Button
            key={other}
            label={t(
              other === 'passkey'
                ? 'login.secondStep.passkey.use'
                : `login.secondStep.${other}.use`,
            )}
            variant="line"
            isFullWidth
            onPress={() => {
              abandon();
              setMethod(other);
              setCode('');
              setError(undefined);
            }}
          />
        ))}
    </View>
  );
}

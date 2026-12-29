import type { Schema } from '@area/api-client';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, BackHandler, Pressable, StyleSheet, Text, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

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
    <View style={styles.form}>
      {isPasskeyHidden ? (
        <Alert>
          {t(
            offered.length === 0
              ? 'login.secondStep.passkey.unsupportedOnly'
              : 'login.secondStep.passkey.unsupported',
          )}
        </Alert>
      ) : null}
      {offered.length === 0 ? null : (
        <>
          {method === 'passkey' ? (
            <>
              <Text style={styles.hint}>{t('login.secondStep.passkey.hint')}</Text>
              {message ? <Alert>{message}</Alert> : null}
            </>
          ) : (
            <TextField
              autoFocus
              label={t(`login.secondStep.${method}.label`)}
              description={t(`login.secondStep.${method}.hint`)}
              value={code}
              onChangeText={setCode}
              onSubmitEditing={() => void submit()}
              keyboardType={method === 'totp' ? 'number-pad' : 'default'}
              autoCapitalize={method === 'totp' ? 'none' : 'characters'}
              autoCorrect={false}
              autoComplete={method === 'totp' ? 'one-time-code' : 'off'}
              returnKeyType="go"
              error={message}
            />
          )}
          <Button
            onPress={() => void submit()}
            isPending={isPending}
            pendingLabel={t(
              method === 'passkey'
                ? 'login.secondStep.passkey.pending'
                : 'login.secondStep.submit.pending',
            )}
          >
            {t(
              method === 'passkey'
                ? 'login.secondStep.passkey.use'
                : 'login.secondStep.submit.default',
            )}
          </Button>
        </>
      )}
      {offered
        .filter((other) => other !== method)
        .map((other) => (
          <SecondaryAction
            key={other}
            label={t(
              other === 'passkey'
                ? 'login.secondStep.passkey.use'
                : `login.secondStep.${other}.use`,
            )}
            onPress={() => {
              abandon();
              setMethod(other);
              setCode('');
              setError(undefined);
            }}
          />
        ))}
      <SecondaryAction label={t('login.secondStep.back.default')} onPress={onBack} />
    </View>
  );
}

function SecondaryAction({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <Pressable accessibilityRole="button" onPress={onPress} style={styles.action}>
      <Text style={styles.actionText}>{label}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  form: { gap: tokens.space4 },
  hint: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
  action: { minHeight: tokens.targetMin, justifyContent: 'center', alignItems: 'center' },
  actionText: {
    color: tokens.colorPrimary,
    fontSize: tokens.fontSizeMd,
    textDecorationLine: 'underline',
  },
});

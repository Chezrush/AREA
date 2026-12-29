import type { Schema } from '@area/api-client';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, BackHandler, Pressable, StyleSheet, Text, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import type { Challenge } from './auth';

/** Props of {@link SecondStepForm}. */
export interface SecondStepFormProps {
  challenge: Challenge;
  /** Sends the code. Resolves with the error code to show, if any, and never rejects. */
  onSubmit: (method: Schema<'SecondStepMethod'>, code: string) => Promise<string | undefined>;
  onBack: () => void;
}

/**
 * Asks for the code of the authenticator application, or for a recovery code. The app cannot use
 * passkeys yet (ADR 0027): an account that has one and no authenticator application is told so.
 */
export function SecondStepForm({ challenge, onSubmit, onBack }: SecondStepFormProps) {
  const { t } = useTranslation();
  const [method, setMethod] = useState<Exclude<Schema<'SecondStepMethod'>, 'passkey'>>(
    challenge.methods.includes('totp') ? 'totp' : 'recovery_code',
  );
  const [code, setCode] = useState('');
  const [error, setError] = useState<string>();
  const [isPending, setPending] = useState(false);
  const other = method === 'totp' ? 'recovery_code' : 'totp';
  const { methods } = challenge;
  const needsPasskeyNotice = methods.includes('passkey') && !methods.includes('totp');
  // Nothing to type: a passkey is the only way left.
  const isPasskeyOnly = needsPasskeyNotice && !methods.includes('recovery_code');

  // The screen stays: a screen reader has to be told that its content changed.
  useEffect(
    () => AccessibilityInfo.announceForAccessibility(t('login.secondStep.title.default')),
    [t],
  );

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
    if (!code.trim()) {
      setError('validation.required');
      return;
    }
    setError(undefined);
    setPending(true);
    try {
      setError(await onSubmit(method, code));
    } catch {
      // The session could not be saved on the phone.
      setError('unknown.default');
    } finally {
      setPending(false);
    }
  };

  return (
    <View style={styles.form}>
      {needsPasskeyNotice ? (
        <Alert>
          {t(isPasskeyOnly ? 'login.secondStep.passkey.only' : 'login.secondStep.passkey.notYet')}
        </Alert>
      ) : null}
      {isPasskeyOnly ? null : (
        <>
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
            error={error && errorMessage(t, error)}
          />
          <Button
            onPress={() => void submit()}
            isPending={isPending}
            pendingLabel={t('login.secondStep.submit.pending')}
          >
            {t('login.secondStep.submit.default')}
          </Button>
        </>
      )}
      {challenge.methods.includes(other) ? (
        <SecondaryAction
          label={t(`login.secondStep.${other}.use`)}
          onPress={() => {
            setMethod(other);
            setCode('');
            setError(undefined);
          }}
        />
      ) : null}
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
  action: { minHeight: tokens.targetMin, justifyContent: 'center', alignItems: 'center' },
  actionText: {
    color: tokens.colorPrimary,
    fontSize: tokens.fontSizeMd,
    textDecorationLine: 'underline',
  },
});

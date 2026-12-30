import type { Schema } from '@area/api-client';
import { Button, TextField } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, BackHandler, View } from 'react-native';

import { errorMessage } from '@/i18n/errorMessage';

import type { Challenge } from './auth';

/** Props of {@link SecondStepForm}. */
export interface SecondStepFormProps {
  challenge: Challenge;
  /** Sends the code. Resolves with the error code to show, if any, and never rejects. */
  onSubmit: (method: Schema<'SecondStepMethod'>, code: string) => Promise<string | undefined>;
  onBack: () => void;
}

/** Asks for the code of the authenticator application, or for a recovery code. */
export function SecondStepForm({ challenge, onSubmit, onBack }: SecondStepFormProps) {
  const { t } = useTranslation();
  const [method, setMethod] = useState<Schema<'SecondStepMethod'>>(
    challenge.methods.includes('totp') ? 'totp' : 'recovery_code',
  );
  const [code, setCode] = useState('');
  const [error, setError] = useState<string>();
  const [isPending, setPending] = useState(false);
  const other = method === 'totp' ? 'recovery_code' : 'totp';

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
    <View style={{ gap: space['4'] }}>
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
        {...(error !== undefined && { error: errorMessage(t, error) })}
      />
      <Button
        label={t('login.secondStep.submit.default')}
        isFullWidth
        isPending={isPending}
        pendingLabel={t('login.secondStep.submit.pending')}
        onPress={() => void submit()}
      />
      {challenge.methods.includes(other) ? (
        <Button
          label={t(`login.secondStep.${other}.use`)}
          variant="line"
          isFullWidth
          onPress={() => {
            setMethod(other);
            setCode('');
            setError(undefined);
          }}
        />
      ) : null}
    </View>
  );
}

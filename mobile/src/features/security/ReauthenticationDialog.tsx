import { useMutation } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { StyleSheet, Text } from 'react-native';

import { ApiError, bodyOrThrow } from '@/api/ApiError';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { TextField } from '@/components/TextField';
import { askPasskey, cancelPasskey } from '@/features/auth/passkey';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { throwIfAborted } from './factorsApi';
import { failureCode } from './nameError';

interface ReauthenticationDialogProps {
  hasPasskey: boolean;
  onConfirmed: () => void;
  onCancel: () => void;
}

/** Asks the user to prove who they are again, with the password or a passkey. */
export function ReauthenticationDialog({
  hasPasskey,
  onConfirmed,
  onCancel,
}: ReauthenticationDialogProps) {
  const { t } = useTranslation();
  const { api } = useSession();
  const { address } = useServerAddress();
  const [password, setPassword] = useState('');
  const [fieldError, setFieldError] = useState<string>();
  const [formError, setFormError] = useState<string>();
  const request = useRef<AbortController>(null);

  // A passkey request left behind must not confirm anything later.
  useEffect(
    () => () => {
      if (!request.current) return;
      request.current.abort();
      cancelPasskey();
    },
    [],
  );

  const withPassword = useMutation({
    mutationFn: async () => {
      if (!api) throw new ApiError('unknown.default');
      await bodyOrThrow(api.POST('/v1/auth/reauthenticate', { body: { password } }));
    },
    // The password does not stay in the cache of the mutations.
    gcTime: 0,
  });
  const withPasskey = useMutation({
    mutationFn: async (signal: AbortSignal) => {
      if (!api) throw new ApiError('unknown.default');
      const { publicKey } = await bodyOrThrow(api.POST('/v1/auth/reauthenticate/passkey-options'));
      throwIfAborted(signal);
      const credential = await askPasskey(address, publicKey);
      throwIfAborted(signal);
      await bodyOrThrow(
        api.POST('/v1/auth/reauthenticate', { body: { method: 'passkey', credential } }),
      );
    },
  });
  const isPending = withPassword.isPending || withPasskey.isPending;

  const start = () => {
    setFormError(undefined);
    setFieldError(undefined);
  };

  const submit = () => {
    if (isPending) return;
    start();
    if (!password) {
      setFieldError(errorMessage(t, 'validation.required'));
      return;
    }
    withPassword.mutate(undefined, {
      onSuccess: onConfirmed,
      onError: (refusal) => {
        const code = failureCode(refusal);
        if (code !== 'auth.invalid_credentials') return setFormError(errorMessage(t, code));
        setFieldError(t('security.reauth.wrongPassword'));
      },
    });
  };

  const confirmWithPasskey = () => {
    if (isPending) return;
    start();
    const controller = new AbortController();
    request.current = controller;
    withPasskey.mutate(controller.signal, {
      onSuccess: onConfirmed,
      onError: (refusal) => {
        if (controller.signal.aborted) return;
        const code = failureCode(refusal);
        setFormError(
          code === 'auth.invalid_second_step'
            ? t('login.secondStep.passkey.refused')
            : errorMessage(t, code),
        );
      },
    });
  };

  return (
    <Dialog title={t('security.reauth.title')} onClose={onCancel}>
      <Text style={styles.text}>{t('security.reauth.intro')}</Text>
      {formError ? <Alert>{formError}</Alert> : null}
      <TextField
        label={t('security.reauth.password')}
        value={password}
        onChangeText={setPassword}
        onSubmitEditing={submit}
        secureTextEntry
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="current-password"
        returnKeyType="go"
        error={fieldError}
      />
      <Button
        onPress={submit}
        isPending={withPassword.isPending}
        pendingLabel={t('security.reauth.submit.pending')}
      >
        {t('security.reauth.submit.default')}
      </Button>
      {hasPasskey ? (
        <Button
          variant="secondary"
          onPress={confirmWithPasskey}
          isPending={withPasskey.isPending}
          pendingLabel={t('security.reauth.passkey.pending')}
        >
          {t('security.reauth.passkey.default')}
        </Button>
      ) : null}
      <Button variant="secondary" onPress={onCancel}>
        {t('security.reauth.cancel')}
      </Button>
    </Dialog>
  );
}

const styles = StyleSheet.create({
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

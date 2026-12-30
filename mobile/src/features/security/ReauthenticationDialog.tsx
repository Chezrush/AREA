import { Button, Dialog, DialogButton, FormMessage, Text, TextField } from '@area/ui-native';
import { useMutation } from '@tanstack/react-query';
import { KeyRound, Lock } from 'lucide-react-native';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { ApiError, bodyOrThrow } from '@/api/ApiError';
import { askPasskey, cancelPasskey } from '@/features/auth/passkey';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';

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
    <Dialog
      isOpen
      onOpenChange={onCancel}
      title={t('security.reauth.title')}
      actions={
        <>
          <DialogButton label={t('security.reauth.cancel')} onPress={onCancel} />
          <Button
            label={t('security.reauth.submit.default')}
            size="sm"
            isPending={withPassword.isPending}
            pendingLabel={t('security.reauth.submit.pending')}
            onPress={submit}
          />
        </>
      }
    >
      <Text>{t('security.reauth.intro')}</Text>
      {formError ? <FormMessage>{formError}</FormMessage> : null}
      <TextField
        label={t('security.reauth.password')}
        type="password"
        icon={Lock}
        autoComplete="current-password"
        value={password}
        onChange={setPassword}
        onSubmit={submit}
        returnKey="go"
        {...(fieldError !== undefined && { error: fieldError })}
      />
      {hasPasskey ? (
        <Button
          label={t('security.reauth.passkey.default')}
          icon={KeyRound}
          variant="line"
          isFullWidth
          isPending={withPasskey.isPending}
          pendingLabel={t('security.reauth.passkey.pending')}
          onPress={confirmWithPasskey}
        />
      ) : null}
    </Dialog>
  );
}

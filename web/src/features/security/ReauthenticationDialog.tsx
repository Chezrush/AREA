import { Button, Dialog, FormMessage, Text, TextField } from '@area/ui';
import { useMutation } from '@tanstack/react-query';
import { ShieldCheck } from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import { askPasskey, canUsePasskeys } from '@/features/auth/passkey';
import { errorMessage } from '@/i18n/errorMessage';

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
  const [password, setPassword] = useState('');
  const [fieldError, setFieldError] = useState<string>();
  const [formError, setFormError] = useState<string>();
  const request = useRef<AbortController>(null);
  const field = useRef<HTMLInputElement | null>(null);

  // A passkey request left behind must not confirm anything later.
  useEffect(() => () => request.current?.abort(), []);

  const focusOnMount = useCallback((input: HTMLInputElement | HTMLTextAreaElement | null) => {
    field.current = input as HTMLInputElement | null;
    input?.focus();
  }, []);

  const withPassword = useMutation({
    mutationFn: () => bodyOrThrow(api.POST('/v1/auth/reauthenticate', { body: { password } })),
    // The password does not stay in the cache of the mutations.
    gcTime: 0,
  });
  const withPasskey = useMutation({
    mutationFn: async (signal: AbortSignal) => {
      const { publicKey } = await bodyOrThrow(api.POST('/v1/auth/reauthenticate/passkey-options'));
      signal.throwIfAborted();
      const credential = await askPasskey(publicKey, signal);
      signal.throwIfAborted();
      return bodyOrThrow(
        api.POST('/v1/auth/reauthenticate', { body: { method: 'passkey', credential } }),
      );
    },
  });
  const isPending = withPassword.isPending || withPasskey.isPending;

  const submit = (event?: FormEvent) => {
    event?.preventDefault();
    if (isPending) return;
    setFormError(undefined);
    setFieldError(undefined);
    if (!password) {
      setFieldError(errorMessage(t, 'validation.required'));
      return field.current?.focus();
    }
    withPassword.mutate(undefined, {
      onSuccess: onConfirmed,
      onError: (refusal) => {
        const code = refusal instanceof ApiError ? refusal.code : 'unknown.default';
        if (code !== 'auth.invalid_credentials') return setFormError(errorMessage(t, code));
        setFieldError(t('security.reauth.wrongPassword'));
        field.current?.focus();
      },
    });
  };

  const confirmWithPasskey = () => {
    if (isPending) return;
    setFormError(undefined);
    setFieldError(undefined);
    const controller = new AbortController();
    request.current = controller;
    withPasskey.mutate(controller.signal, {
      onSuccess: onConfirmed,
      onError: (refusal) => {
        if (controller.signal.aborted) return;
        if (refusal instanceof DOMException) {
          return setFormError(t('login.secondStep.passkey.cancelled'));
        }
        const code = refusal instanceof ApiError ? refusal.code : 'unknown.default';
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
      onOpenChange={(isOpen) => isOpen || onCancel()}
      title={t('security.reauth.title')}
      icon={ShieldCheck}
      actions={
        <>
          <Button variant="quiet" label={t('security.reauth.cancel')} onPress={onCancel} />
          {hasPasskey && canUsePasskeys() && (
            <Button
              variant="soft"
              label={t('security.reauth.passkey.default')}
              isPending={withPasskey.isPending}
              pendingLabel={t('security.reauth.passkey.pending')}
              onPress={confirmWithPasskey}
            />
          )}
          <Button
            label={t('security.reauth.submit.default')}
            isPending={withPassword.isPending}
            pendingLabel={t('security.reauth.submit.pending')}
            onPress={() => submit()}
          />
        </>
      }
    >
      <Text>{t('security.reauth.intro')}</Text>
      {formError && <FormMessage>{formError}</FormMessage>}
      <form noValidate onSubmit={submit}>
        <TextField
          inputRef={focusOnMount}
          type="password"
          autoComplete="current-password"
          isRequired
          value={password}
          onChange={setPassword}
          label={t('security.reauth.password')}
          error={fieldError}
        />
      </form>
    </Dialog>
  );
}

import { Button, FormMessage, TextField } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { Plus } from 'lucide-react-native';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { cancelPasskey } from '@/features/auth/passkey';
import { errorMessage } from '@/i18n/errorMessage';

import { useAddPasskey } from './factorsApi';
import { checkName, failureCode, refusedName } from './nameError';
import { type Guard, ReauthenticationCancelled } from './useReauthentication';

interface AddPasskeyFormProps {
  guard: Guard;
  /** Another guarded action is running. */
  isDisabled: boolean;
  onStart: () => void;
  onAdded: (name: string) => void;
}

/** Names a new passkey, then asks the phone to make it. */
export function AddPasskeyForm({ guard, isDisabled, onStart, onAdded }: AddPasskeyFormProps) {
  const { t } = useTranslation();
  const add = useAddPasskey(guard);
  const [name, setName] = useState('');
  const [fieldError, setFieldError] = useState<string>();
  const [formError, setFormError] = useState<string>();
  const request = useRef<AbortController>(null);

  // A request left behind must not add a passkey later.
  useEffect(
    () => () => {
      if (!request.current) return;
      request.current.abort();
      cancelPasskey();
    },
    [],
  );

  const submit = () => {
    if (add.isPending || isDisabled) return;
    const trimmed = name.trim();
    const invalid = checkName(t, trimmed);
    setFieldError(invalid);
    setFormError(undefined);
    if (invalid) return;
    onStart();
    const controller = new AbortController();
    request.current = controller;
    add.mutate(
      { name: trimmed, signal: controller.signal },
      {
        onSuccess: ({ passkey }) => {
          request.current = null;
          setName('');
          onAdded(passkey.name);
          add.reset();
        },
        onError: (refusal) => {
          if (controller.signal.aborted) return;
          request.current = null;
          if (refusal instanceof ReauthenticationCancelled) return;
          const nameError = refusedName(t, refusal);
          if (nameError) return setFieldError(nameError);
          setFormError(errorMessage(t, failureCode(refusal)));
        },
      },
    );
  };

  return (
    <View style={{ gap: space['4'] }}>
      {formError ? <FormMessage>{formError}</FormMessage> : null}
      <TextField
        label={t('security.passkeys.name.label')}
        hint={t('security.passkeys.name.hint')}
        value={name}
        onChange={setName}
        onSubmit={submit}
        returnKey="done"
        {...(fieldError !== undefined && { error: fieldError })}
      />
      <Button
        label={t('security.passkeys.add.submit')}
        icon={Plus}
        isFullWidth
        isDisabled={isDisabled}
        isPending={add.isPending}
        pendingLabel={t('security.passkeys.add.pending')}
        onPress={submit}
      />
    </View>
  );
}

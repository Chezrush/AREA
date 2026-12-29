import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { StyleSheet, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { cancelPasskey } from '@/features/auth/passkey';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { useAddPasskey } from './factorsApi';
import { checkName, failureCode, refusedName } from './nameError';
import { type Guard, ReauthenticationCancelled } from './useReauthentication';

interface AddPasskeyFormProps {
  guard: Guard;
  onStart: () => void;
  /** Recovery codes come with the first second factor of the account only. */
  onAdded: (name: string, recoveryCodes: string[] | undefined) => void;
}

/** Names a new passkey, then asks the phone to make it. */
export function AddPasskeyForm({ guard, onStart, onAdded }: AddPasskeyFormProps) {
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
    if (add.isPending) return;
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
        onSuccess: ({ passkey, recoveryCodes }) => {
          request.current = null;
          setName('');
          onAdded(passkey.name, recoveryCodes);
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
    <View style={styles.form}>
      {formError ? <Alert>{formError}</Alert> : null}
      <TextField
        label={t('security.passkeys.name.label')}
        description={t('security.passkeys.name.hint')}
        value={name}
        onChangeText={setName}
        onSubmitEditing={submit}
        returnKeyType="done"
        error={fieldError}
      />
      <Button
        onPress={submit}
        isPending={add.isPending}
        pendingLabel={t('security.passkeys.add.pending')}
      >
        {t('security.passkeys.add.submit')}
      </Button>
    </View>
  );
}

const styles = StyleSheet.create({
  form: { gap: tokens.space4 },
});

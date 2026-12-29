import type { Schema } from '@area/api-client';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { StyleSheet, Text } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { Dialog } from '@/components/Dialog';
import { TextField } from '@/components/TextField';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { useRenamePasskey } from './factorsApi';
import { checkName, failureCode, refusedName } from './nameError';

interface RenamePasskeyDialogProps {
  passkey: Schema<'Passkey'>;
  onRenamed: (name: string) => void;
  onClose: () => void;
}

/** Gives a passkey another name. */
export function RenamePasskeyDialog({ passkey, onRenamed, onClose }: RenamePasskeyDialogProps) {
  const { t } = useTranslation();
  const rename = useRenamePasskey();
  const [name, setName] = useState(passkey.name);
  const [fieldError, setFieldError] = useState<string>();
  const [formError, setFormError] = useState<string>();

  const submit = () => {
    if (rename.isPending) return;
    const trimmed = name.trim();
    const invalid = checkName(t, trimmed);
    setFieldError(invalid);
    setFormError(undefined);
    if (invalid) return;
    rename.mutate(
      { id: passkey.id, name: trimmed },
      {
        onSuccess: () => onRenamed(trimmed),
        onError: (refusal) => {
          const nameError = refusedName(t, refusal);
          if (nameError) return setFieldError(nameError);
          setFormError(errorMessage(t, failureCode(refusal)));
        },
      },
    );
  };

  return (
    <Dialog title={t('security.passkeys.rename.title')} onClose={onClose}>
      {formError ? <Alert>{formError}</Alert> : null}
      <TextField
        label={t('security.passkeys.name.label')}
        value={name}
        onChangeText={setName}
        onSubmitEditing={submit}
        returnKeyType="done"
        error={fieldError}
      />
      <Button
        onPress={submit}
        isPending={rename.isPending}
        pendingLabel={t('security.passkeys.rename.pending')}
      >
        {t('security.passkeys.rename.submit')}
      </Button>
      <Button variant="secondary" onPress={onClose}>
        {t('security.passkeys.rename.cancel')}
      </Button>
    </Dialog>
  );
}

interface DeletePasskeyDialogProps {
  passkey: Schema<'Passkey'>;
  /** No other second factor is left after it. */
  isLastFactor: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

/** Asks before a passkey is removed, and says what goes with it. */
export function DeletePasskeyDialog({
  passkey,
  isLastFactor,
  onConfirm,
  onClose,
}: DeletePasskeyDialogProps) {
  const { t } = useTranslation();

  return (
    <Dialog title={t('security.passkeys.delete.title', { name: passkey.name })} onClose={onClose}>
      <Text style={styles.text}>{t('security.passkeys.delete.text')}</Text>
      {isLastFactor ? <Alert>{t('security.passkeys.delete.last')}</Alert> : null}
      <Button onPress={onConfirm}>{t('security.passkeys.delete.submit')}</Button>
      <Button variant="secondary" onPress={onClose}>
        {t('security.passkeys.delete.cancel')}
      </Button>
    </Dialog>
  );
}

const styles = StyleSheet.create({
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

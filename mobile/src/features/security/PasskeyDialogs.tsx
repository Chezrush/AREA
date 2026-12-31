import type { Schema } from '@area/api-client';
import { Button, Dialog, DialogButton, FormMessage, Text, TextField } from '@area/ui-native';
import { Trash2 } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { errorMessage } from '@/i18n/errorMessage';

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
    <Dialog
      isOpen
      onOpenChange={onClose}
      title={t('security.passkeys.rename.title')}
      actions={
        <>
          <DialogButton label={t('security.passkeys.rename.cancel')} onPress={onClose} />
          <Button
            label={t('security.passkeys.rename.submit')}
            size="sm"
            isPending={rename.isPending}
            pendingLabel={t('security.passkeys.rename.pending')}
            onPress={submit}
          />
        </>
      }
    >
      {formError ? <FormMessage>{formError}</FormMessage> : null}
      <TextField
        label={t('security.passkeys.name.label')}
        value={name}
        onChange={setName}
        onSubmit={submit}
        returnKey="done"
        {...(fieldError !== undefined && { error: fieldError })}
      />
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
    <Dialog
      isOpen
      isDanger
      onOpenChange={onClose}
      title={t('security.passkeys.delete.title', { name: passkey.name })}
      icon={Trash2}
      actions={
        <>
          <DialogButton label={t('security.passkeys.delete.cancel')} onPress={onClose} />
          <Button
            label={t('security.passkeys.delete.submit')}
            variant="danger"
            size="sm"
            onPress={onConfirm}
          />
        </>
      }
    >
      <Text>{t('security.passkeys.delete.text')}</Text>
      {isLastFactor ? <FormMessage>{t('security.passkeys.delete.last')}</FormMessage> : null}
    </Dialog>
  );
}

import type { Schema } from '@area/api-client';
import { Button, Dialog, FormMessage, Text, TextField } from '@area/ui';
import { Trash2 } from 'lucide-react';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '@/app/ApiError';
import { checkName, refusedName } from '@/features/security/nameError';
import { useRenamePasskey } from '@/features/security/passkeyActions';
import { errorMessage } from '@/i18n/errorMessage';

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

  const submit = (event?: FormEvent) => {
    event?.preventDefault();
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
          const code = refusal instanceof ApiError ? refusal.code : 'unknown.default';
          setFormError(errorMessage(t, code));
        },
      },
    );
  };

  return (
    <Dialog
      isOpen
      onOpenChange={(isOpen) => isOpen || onClose()}
      title={t('security.passkeys.rename.title')}
      actions={
        <>
          <Button variant="quiet" label={t('security.passkeys.rename.cancel')} onPress={onClose} />
          <Button
            label={t('security.passkeys.rename.submit')}
            isPending={rename.isPending}
            pendingLabel={t('security.passkeys.rename.pending')}
            onPress={() => submit()}
          />
        </>
      }
    >
      {formError && <FormMessage>{formError}</FormMessage>}
      <form noValidate onSubmit={submit}>
        <TextField
          value={name}
          onChange={setName}
          isRequired
          autoComplete="off"
          label={t('security.passkeys.name.label')}
          error={fieldError}
        />
      </form>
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
      onOpenChange={(isOpen) => isOpen || onClose()}
      title={t('security.passkeys.delete.title', { name: passkey.name })}
      icon={Trash2}
      actions={
        <>
          <Button variant="soft" label={t('security.passkeys.delete.cancel')} onPress={onClose} />
          <Button
            variant="danger"
            label={t('security.passkeys.delete.submit')}
            onPress={onConfirm}
          />
        </>
      }
    >
      <Text>{t('security.passkeys.delete.text')}</Text>
      {isLastFactor && <Text tone="danger">{t('security.passkeys.delete.last')}</Text>}
    </Dialog>
  );
}

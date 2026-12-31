import type { Schema } from '@area/api-client';
import { Button, FormMessage, Panel, SettingList, SettingRow, Text } from '@area/ui';
import { useIsMutating } from '@tanstack/react-query';
import { Pencil, Trash2 } from 'lucide-react';
import { useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '@/app/ApiError';
import { focusTitle } from '@/components/focusTitle';
import { AddPasskeyForm } from '@/features/security/AddPasskeyForm';
import { DeletePasskeyDialog, RenamePasskeyDialog } from '@/features/security/PasskeyDialogs';
import { useDeletePasskey } from '@/features/security/passkeyActions';
import {
  GUARDED_KEY,
  type Guard,
  ReauthenticationCancelled,
} from '@/features/security/useReauthentication';
import { errorMessage } from '@/i18n/errorMessage';

type Passkey = Schema<'Passkey'>;

interface PasskeySectionProps {
  factors: Schema<'Factors'>;
  guard: Guard;
}

/** The passkeys of the account: add, list, rename and delete them. */
export function PasskeySection({ factors, guard }: PasskeySectionProps) {
  const { t, i18n } = useTranslation();
  const remove = useDeletePasskey(guard);
  const isBusy = useIsMutating({ mutationKey: GUARDED_KEY }) > 0;
  const [renamed, setRenamed] = useState<Passkey>();
  const [deleted, setDeleted] = useState<Passkey>();
  const [done, setDone] = useState<string>();
  const [error, setError] = useState<string>();
  const nameField = useRef<HTMLInputElement | HTMLTextAreaElement>(null);
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium' });
  const day = (value: string) => date.format(new Date(value));
  const { passkeys, totp } = factors;

  const say = (message?: string) => {
    setDone(message);
    setError(undefined);
  };

  const confirmDelete = ({ id, name }: Passkey) => {
    setDeleted(undefined);
    if (isBusy) return;
    say();
    remove.mutate(id, {
      onSuccess: () => {
        say(t('security.passkeys.delete.done', { name }));
        // The button that had the focus is gone with its row.
        if (nameField.current) nameField.current.focus();
        else focusTitle();
      },
      onError: (refusal) => {
        if (refusal instanceof ReauthenticationCancelled) return;
        const code = refusal instanceof ApiError ? refusal.code : 'unknown.default';
        setError(errorMessage(t, code));
      },
    });
  };

  return (
    <Panel title={t('security.passkeys.title')} size="poster">
      <div className="flex flex-col gap-[18px] [overflow-wrap:anywhere]">
        <Text tone="muted">{t('security.passkeys.intro')}</Text>
        {done && <FormMessage kind="success">{done}</FormMessage>}
        {error && <FormMessage>{error}</FormMessage>}
        {passkeys.length === 0 ? (
          <Text>{t('security.passkeys.empty')}</Text>
        ) : (
          <SettingList label={t('security.passkeys.list')}>
            {passkeys.map((passkey) => (
              <SettingRow
                key={passkey.id}
                title={passkey.name}
                description={`${t('security.passkeys.added', { date: day(passkey.createdAt) })} · ${
                  passkey.lastUsedAt
                    ? t('security.passkeys.used', { date: day(passkey.lastUsedAt) })
                    : t('security.passkeys.neverUsed')
                }`}
                {...(passkey.synced && { note: t('security.passkeys.synced') })}
              >
                {() => (
                  <div className="flex flex-wrap justify-end gap-3 max-md:justify-start">
                    <Button
                      variant="soft"
                      size="sm"
                      icon={Pencil}
                      label={t('security.passkeys.rename.button')}
                      aria-label={t('security.passkeys.rename.label', { name: passkey.name })}
                      onPress={() => setRenamed(passkey)}
                    />
                    <Button
                      variant="soft"
                      size="sm"
                      icon={Trash2}
                      label={t('security.passkeys.delete.button')}
                      aria-label={t('security.passkeys.delete.label', { name: passkey.name })}
                      isDisabled={isBusy && remove.variables !== passkey.id}
                      isPending={remove.isPending && remove.variables === passkey.id}
                      pendingLabel={t('security.passkeys.delete.pending')}
                      onPress={() => setDeleted(passkey)}
                    />
                  </div>
                )}
              </SettingRow>
            ))}
          </SettingList>
        )}
        <AddPasskeyForm
          guard={guard}
          inputRef={nameField}
          isDisabled={isBusy}
          onStart={() => say()}
          onAdded={(name) => say(t('security.passkeys.add.done', { name }))}
        />
      </div>
      {renamed && (
        <RenamePasskeyDialog
          passkey={renamed}
          onClose={() => setRenamed(undefined)}
          onRenamed={(name) => {
            setRenamed(undefined);
            say(t('security.passkeys.rename.done', { name }));
          }}
        />
      )}
      {deleted && (
        <DeletePasskeyDialog
          passkey={deleted}
          isLastFactor={passkeys.length === 1 && !totp.enabled}
          onClose={() => setDeleted(undefined)}
          onConfirm={() => confirmDelete(deleted)}
        />
      )}
    </Panel>
  );
}

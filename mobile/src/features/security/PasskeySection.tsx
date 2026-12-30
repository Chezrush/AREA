import type { Schema } from '@area/api-client';
import { Button, Card, FormMessage, Heading, Text } from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useIsMutating } from '@tanstack/react-query';
import { Pencil, Trash2 } from 'lucide-react-native';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { View } from 'react-native';

import { canUsePasskeys, passkeyDomain } from '@/features/auth/passkey';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';

import { AddPasskeyForm } from './AddPasskeyForm';
import { useDeletePasskey } from './factorsApi';
import { failureCode } from './nameError';
import { DeletePasskeyDialog, RenamePasskeyDialog } from './PasskeyDialogs';
import { GUARDED_KEY, type Guard, ReauthenticationCancelled } from './useReauthentication';

type Passkey = Schema<'Passkey'>;

interface PasskeySectionProps {
  factors: Schema<'Factors'>;
  guard: Guard;
}

/**
 * The passkeys of the account: add, list, rename and delete them. Listing, renaming and deleting
 * work on any phone; adding one needs passkeys on the phone and on the server.
 */
export function PasskeySection({ factors, guard }: PasskeySectionProps) {
  const { t, i18n } = useTranslation();
  const { address } = useServerAddress();
  const remove = useDeletePasskey(guard);
  const isBusy = useIsMutating({ mutationKey: GUARDED_KEY }) > 0;
  const [renamed, setRenamed] = useState<Passkey>();
  const [deleted, setDeleted] = useState<Passkey>();
  const [done, setDone] = useState<string>();
  const [error, setError] = useState<string>();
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
      onSuccess: () => say(t('security.passkeys.delete.done', { name })),
      onError: (refusal) => {
        if (refusal instanceof ReauthenticationCancelled) return;
        setError(errorMessage(t, failureCode(refusal)));
      },
    });
  };

  const unavailable = !canUsePasskeys()
    ? t('security.passkeys.add.unsupported')
    : passkeyDomain(address) === null
      ? t('security.passkeys.add.noDomain', { address })
      : undefined;

  return (
    <View style={{ gap: space['4'] }}>
      <View style={{ gap: space['2'] }}>
        <Heading level={2} size="title">
          {t('security.passkeys.title')}
        </Heading>
        <Text tone="muted">{t('security.passkeys.intro')}</Text>
      </View>
      {done ? <FormMessage kind="success">{done}</FormMessage> : null}
      {error ? <FormMessage>{error}</FormMessage> : null}
      {passkeys.length === 0 ? (
        <Text>{t('security.passkeys.empty')}</Text>
      ) : (
        <View
          role="list"
          accessibilityLabel={t('security.passkeys.list')}
          style={{ gap: space['3'] }}
        >
          {passkeys.map((passkey) => (
            <View key={passkey.id} role="listitem">
              <Card>
                <Text variant="strong">{passkey.name}</Text>
                <Text variant="label" tone="muted">
                  {t('security.passkeys.added', { date: day(passkey.createdAt) })}
                </Text>
                <Text variant="label" tone="muted">
                  {passkey.lastUsedAt
                    ? t('security.passkeys.used', { date: day(passkey.lastUsedAt) })
                    : t('security.passkeys.neverUsed')}
                </Text>
                {passkey.synced ? (
                  <Text variant="label" tone="muted">
                    {t('security.passkeys.synced')}
                  </Text>
                ) : null}
                <View
                  style={{
                    flexDirection: 'row',
                    flexWrap: 'wrap',
                    gap: space['2'],
                    marginTop: space['2'],
                  }}
                >
                  <Button
                    label={t('security.passkeys.rename.button')}
                    aria-label={t('security.passkeys.rename.label', { name: passkey.name })}
                    icon={Pencil}
                    variant="soft"
                    size="sm"
                    onPress={() => setRenamed(passkey)}
                  />
                  <Button
                    label={t('security.passkeys.delete.button')}
                    aria-label={t('security.passkeys.delete.label', { name: passkey.name })}
                    icon={Trash2}
                    variant="soft"
                    size="sm"
                    isDisabled={isBusy}
                    isPending={remove.isPending && remove.variables === passkey.id}
                    pendingLabel={t('security.passkeys.delete.pending')}
                    onPress={() => setDeleted(passkey)}
                  />
                </View>
              </Card>
            </View>
          ))}
        </View>
      )}
      {unavailable ? (
        <Text>{unavailable}</Text>
      ) : (
        <AddPasskeyForm
          guard={guard}
          isDisabled={isBusy}
          onStart={() => say()}
          onAdded={(name) => say(t('security.passkeys.add.done', { name }))}
        />
      )}
      {renamed ? (
        <RenamePasskeyDialog
          passkey={renamed}
          onClose={() => setRenamed(undefined)}
          onRenamed={(name) => {
            setRenamed(undefined);
            say(t('security.passkeys.rename.done', { name }));
          }}
        />
      ) : null}
      {deleted ? (
        <DeletePasskeyDialog
          passkey={deleted}
          isLastFactor={passkeys.length === 1 && !totp.enabled}
          onClose={() => setDeleted(undefined)}
          onConfirm={() => confirmDelete(deleted)}
        />
      ) : null}
    </View>
  );
}

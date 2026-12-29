import type { Schema } from '@area/api-client';
import { useIsMutating } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AccessibilityInfo, StyleSheet, Text, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { canUsePasskeys, passkeyDomain } from '@/features/auth/passkey';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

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
    // A live region only speaks on Android.
    if (message) AccessibilityInfo.announceForAccessibility(message);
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
    <View style={styles.section}>
      <Text accessibilityRole="header" style={styles.title}>
        {t('security.passkeys.title')}
      </Text>
      <Text style={styles.muted}>{t('security.passkeys.intro')}</Text>
      {done ? <Text style={styles.text}>{done}</Text> : null}
      {error ? <Alert>{error}</Alert> : null}
      {passkeys.length === 0 ? (
        <Text style={styles.text}>{t('security.passkeys.empty')}</Text>
      ) : (
        <View accessibilityLabel={t('security.passkeys.list')} style={styles.list}>
          {passkeys.map((passkey) => (
            <View key={passkey.id} style={styles.row}>
              <Text style={styles.name}>{passkey.name}</Text>
              <Text style={styles.muted}>
                {t('security.passkeys.added', { date: day(passkey.createdAt) })}
              </Text>
              <Text style={styles.muted}>
                {passkey.lastUsedAt
                  ? t('security.passkeys.used', { date: day(passkey.lastUsedAt) })
                  : t('security.passkeys.neverUsed')}
              </Text>
              {passkey.synced ? (
                <Text style={styles.muted}>{t('security.passkeys.synced')}</Text>
              ) : null}
              <Button
                variant="secondary"
                accessibilityLabel={t('security.passkeys.rename.label', { name: passkey.name })}
                onPress={() => setRenamed(passkey)}
              >
                {t('security.passkeys.rename.button')}
              </Button>
              <Button
                variant="secondary"
                accessibilityLabel={t('security.passkeys.delete.label', { name: passkey.name })}
                disabled={isBusy}
                isPending={remove.isPending && remove.variables === passkey.id}
                pendingLabel={t('security.passkeys.delete.pending')}
                onPress={() => setDeleted(passkey)}
              >
                {t('security.passkeys.delete.button')}
              </Button>
            </View>
          ))}
        </View>
      )}
      {unavailable ? (
        <Text style={styles.text}>{unavailable}</Text>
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

const styles = StyleSheet.create({
  section: { gap: tokens.space4 },
  title: { color: tokens.colorText, fontSize: tokens.fontSizeLg, fontWeight: '600' },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
  muted: { color: tokens.colorTextMuted, fontSize: tokens.fontSizeSm },
  list: { gap: tokens.space3 },
  row: {
    gap: tokens.space2,
    padding: tokens.space3,
    borderWidth: 1,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusMd,
  },
  name: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontWeight: '600' },
});

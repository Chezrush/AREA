import { Stack } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { ActivityIndicator, ScrollView, StyleSheet, Text } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { canUsePasskeys, passkeyDomain } from '@/features/auth/passkey';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { useFactors } from './factorsApi';
import { failureCode } from './nameError';
import { PasskeySection } from './PasskeySection';
import { useReauthentication } from './useReauthentication';

/** Second factors of the account: its passkeys. `PendingRecoveryCodes` shows the codes. */
export function SecurityScreen() {
  const { t } = useTranslation();
  const { address } = useServerAddress();
  const factors = useFactors();
  const { guard, dialog } = useReauthentication(
    (factors.data?.passkeys.length ?? 0) > 0 && canUsePasskeys() && passkeyDomain(address) !== null,
  );
  const isServerUnsupported =
    factors.isError && failureCode(factors.error) === 'server.unsupported';

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('security.title.default') }} />
      <Text style={styles.text}>{t('security.intro.default')}</Text>
      {factors.isPending ? (
        <ActivityIndicator
          accessibilityLabel={t('security.loading.default')}
          color={tokens.colorPrimary}
        />
      ) : null}
      {isServerUnsupported ? <Alert>{t('security.serverUnsupported')}</Alert> : null}
      {factors.isError && !isServerUnsupported && !factors.data ? (
        <>
          <Alert>{errorMessage(t, failureCode(factors.error))}</Alert>
          <Button onPress={() => void factors.refetch()}>{t('security.retry')}</Button>
        </>
      ) : null}
      {factors.data ? <PasskeySection factors={factors.data} guard={guard} /> : null}
      {dialog}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flexGrow: 1,
    gap: tokens.space4,
    padding: tokens.space4,
    backgroundColor: tokens.colorBackground,
  },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

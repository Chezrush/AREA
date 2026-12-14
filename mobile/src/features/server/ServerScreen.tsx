import { useMutation } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { tokens } from '@/theme/tokens';
import { checkServer, type ServerCheckFailure } from './checkServer';
import { useServerAddress } from './ServerAddressProvider';

const failureKeys = {
  invalid_address: 'server.result.invalidAddress',
  unreachable: 'server.result.unreachable',
  timeout: 'server.result.timeout',
  not_area: 'server.result.notArea',
  incompatible: 'server.result.incompatible',
} as const satisfies Record<ServerCheckFailure, string>;

/**
 * Screen where the user enters the server address. The address is checked, saved only when the
 * check passes, then the user continues to the app.
 */
export function ServerScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const saved = useServerAddress();
  const [address, setAddress] = useState(saved.address ?? '');
  const check = useMutation({
    mutationFn: async (input: string) => {
      const result = await checkServer(input);
      if (result.ok) {
        await saved.setAddress(result.address);
      }
      return result;
    },
  });
  const submit = () => check.mutate(address);
  const leave = () => (router.canGoBack() ? router.back() : router.replace('/'));

  return (
    <ScrollView contentContainerStyle={styles.screen} keyboardShouldPersistTaps="handled">
      <Stack.Screen options={{ title: t('server.title.default') }} />
      <Text style={styles.intro}>{t('server.intro.default')}</Text>
      <TextField
        label={t('server.address.label')}
        description={t('server.address.hint')}
        value={address}
        onChangeText={setAddress}
        onSubmitEditing={submit}
        keyboardType="url"
        autoCapitalize="none"
        autoCorrect={false}
        returnKeyType="go"
      />
      <Button onPress={submit} isPending={check.isPending} pendingLabel={t('server.check.loading')}>
        {t('server.check.default')}
      </Button>
      {check.data && !check.data.ok ? <Alert>{t(failureKeys[check.data.reason])}</Alert> : null}
      {check.data?.ok ? (
        <>
          <Connected address={check.data.address} degraded={check.data.degraded} />
          <Button onPress={leave}>{t('server.continue.default')}</Button>
        </>
      ) : null}
    </ScrollView>
  );
}

/** Confirms the saved server, with a warning when it is degraded; read out when it appears. */
function Connected({ address, degraded }: { address: string; degraded: boolean }) {
  const { t } = useTranslation();

  return (
    <View accessible accessibilityLiveRegion="polite" style={styles.connected}>
      <Text style={styles.connectedText}>
        {t(degraded ? 'server.result.degraded' : 'server.result.success', { address })}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  screen: {
    flexGrow: 1,
    gap: tokens.space4,
    padding: tokens.space4,
    backgroundColor: tokens.colorBackground,
  },
  intro: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
  connected: {
    padding: tokens.space3,
    borderWidth: 2,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusSm,
    backgroundColor: tokens.colorBackground,
  },
  connectedText: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

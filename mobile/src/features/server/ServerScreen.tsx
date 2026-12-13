import { useMutation } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { Button } from '@/components/Button';
import { TextField } from '@/components/TextField';
import { tokens } from '@/theme/tokens';
import { checkServer, type ServerCheck, type ServerCheckFailure } from './checkServer';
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
        hint={t('server.address.hint')}
        value={address}
        onChangeText={setAddress}
        onSubmitEditing={submit}
        keyboardType="url"
        autoCapitalize="none"
        autoCorrect={false}
        returnKeyType="go"
      />
      <Button
        label={t(check.isPending ? 'server.check.loading' : 'server.check.default')}
        onPress={submit}
        loading={check.isPending}
      />
      {check.data ? <Result result={check.data} /> : null}
      {check.data?.ok ? <Button label={t('server.continue.default')} onPress={leave} /> : null}
    </ScrollView>
  );
}

/** Outcome of the check, announced by screen readers as soon as it appears. */
function Result({ result }: { result: ServerCheck }) {
  const { t } = useTranslation();
  const message = result.ok
    ? t(result.degraded ? 'server.result.degraded' : 'server.result.success', {
        address: result.address,
      })
    : t(failureKeys[result.reason]);

  return (
    <View
      accessible
      accessibilityLiveRegion="polite"
      accessibilityRole={result.ok ? 'text' : 'alert'}
      style={[styles.result, result.ok && !result.degraded ? styles.success : styles.problem]}
    >
      <Text style={styles.resultText}>{message}</Text>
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
  result: {
    padding: tokens.space3,
    borderWidth: 2,
    borderRadius: tokens.radiusSm,
    backgroundColor: tokens.colorBackground,
  },
  // Colour only marks the frame; the message itself says what happened.
  success: { borderColor: tokens.colorTextMuted },
  problem: { borderColor: tokens.colorAccent },
  resultText: { color: tokens.colorText, fontSize: tokens.fontSizeMd },
});

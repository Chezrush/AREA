import { Button, FormMessage, Notice, Text, TextField } from '@area/ui-native';
import { useMutation } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { Screen } from '@/components/Screen';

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
    <Screen>
      <Stack.Screen options={{ title: t('server.title.default') }} />
      <Text>{t('server.intro.default')}</Text>
      <TextField
        label={t('server.address.label')}
        hint={t('server.address.hint')}
        type="url"
        value={address}
        onChange={setAddress}
        onSubmit={submit}
        returnKey="go"
      />
      <Button
        label={t('server.check.default')}
        isFullWidth
        isPending={check.isPending}
        pendingLabel={t('server.check.loading')}
        onPress={submit}
      />
      {check.data && !check.data.ok ? (
        <FormMessage>{t(failureKeys[check.data.reason])}</FormMessage>
      ) : null}
      {check.data?.ok ? (
        <>
          <Connected address={check.data.address} degraded={check.data.degraded} />
          <Button label={t('server.continue.default')} isFullWidth onPress={leave} />
        </>
      ) : null}
    </Screen>
  );
}

/** Confirms the saved server, with a warning when it is degraded; read out when it appears. */
function Connected({ address, degraded }: { address: string; degraded: boolean }) {
  const { t } = useTranslation();

  return degraded ? (
    <Notice kind="warning" title={t('server.result.degraded', { address })} />
  ) : (
    <FormMessage kind="success">{t('server.result.success', { address })}</FormMessage>
  );
}

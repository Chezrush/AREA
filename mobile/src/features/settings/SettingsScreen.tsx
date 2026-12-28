import { Button, Text } from '@area/ui-native';
import { useMutation, useQuery } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';

import { Screen } from '@/components/Screen';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

/** Account and server: who is logged in, on which server, change the server, log out. */
export function SettingsScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { address } = useServerAddress();
  const { api, signOut } = useSession();
  const me = useQuery({
    queryKey: ['me', address],
    queryFn: async () => (await api?.GET('/v1/auth/me'))?.data ?? null,
    enabled: api !== null,
  });
  const logout = useMutation({
    mutationFn: async () => {
      // The phone forgets the session even if the server cannot be told, so nobody stays stuck.
      await api?.POST('/v1/auth/logout').catch(() => undefined);
      await signOut();
    },
  });

  return (
    <Screen hasHeader>
      <Stack.Screen options={{ title: t('settings.title.default') }} />
      {me.data ? <Text>{t('settings.signedInAs.default', { email: me.data.email })}</Text> : null}
      <Text>{t('settings.server.default', { address })}</Text>
      <Button
        label={t('settings.changeServer.default')}
        variant="soft"
        isFullWidth
        onPress={() => router.push('/server')}
      />
      <Button
        label={t('settings.logout.default')}
        variant="line"
        isFullWidth
        isPending={logout.isPending}
        pendingLabel={t('settings.logout.pending')}
        onPress={() => logout.mutate()}
      />
    </Screen>
  );
}

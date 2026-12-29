import { useMutation, useQuery } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { ScrollView, StyleSheet, Text } from 'react-native';

import { Button } from '@/components/Button';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { tokens } from '@/theme/tokens';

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
    <ScrollView contentContainerStyle={styles.screen}>
      <Stack.Screen options={{ title: t('settings.title.default') }} />
      {me.data ? (
        <Text style={styles.text}>
          {t('settings.signedInAs.default', { email: me.data.email })}
        </Text>
      ) : null}
      <Text style={styles.text}>{t('settings.server.default', { address })}</Text>
      <Button onPress={() => router.push('/security')}>{t('security.open')}</Button>
      <Button onPress={() => router.push('/server')}>{t('settings.changeServer.default')}</Button>
      <Button
        onPress={() => logout.mutate()}
        isPending={logout.isPending}
        pendingLabel={t('settings.logout.pending')}
      >
        {t('settings.logout.default')}
      </Button>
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

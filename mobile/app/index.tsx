import { useMutation, useQuery } from '@tanstack/react-query';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { StyleSheet, Text, View } from 'react-native';

import { Button } from '@/components/Button';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { tokens } from '@/theme/tokens';

/** Home screen, a placeholder until the workflow list (MOB-4): account, server and logout. */
export default function HomeScreen() {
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
    <View style={styles.container}>
      <Stack.Screen options={{ title: t('home.title.default') }} />
      <Text style={styles.text}>{t('home.welcome.default')}</Text>
      {me.data ? (
        <Text style={styles.text}>{t('home.signedInAs.default', { email: me.data.email })}</Text>
      ) : null}
      <Text style={styles.text}>{t('home.server.default', { address })}</Text>
      <Button onPress={() => router.push('/server')}>{t('home.changeServer.default')}</Button>
      <Button
        onPress={() => logout.mutate()}
        isPending={logout.isPending}
        pendingLabel={t('home.logout.pending')}
      >
        {t('home.logout.default')}
      </Button>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    gap: tokens.space4,
    padding: tokens.space4,
    backgroundColor: tokens.colorBackground,
    justifyContent: 'center',
  },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd, textAlign: 'center' },
});

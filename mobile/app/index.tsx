import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { StyleSheet, Text, View } from 'react-native';

import { Button } from '@/components/Button';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { tokens } from '@/theme/tokens';

/** Home screen, a placeholder until the login screen exists; it shows and changes the server. */
export default function HomeScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { address } = useServerAddress();

  return (
    <View style={styles.container}>
      <Stack.Screen options={{ title: t('home.title.default') }} />
      <Text style={styles.text}>{t('home.welcome.default')}</Text>
      <Text style={styles.text}>{t('home.server.default', { address })}</Text>
      <Button label={t('home.changeServer.default')} onPress={() => router.push('/server')} />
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

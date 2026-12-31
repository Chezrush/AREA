import { AppBar, FormMessage, ScreenTitle, Text } from '@area/ui-native';
import { useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';

import { LoadError, Loading } from '@/components/QueryStates';
import { Screen } from '@/components/Screen';
import { canUsePasskeys, passkeyDomain } from '@/features/auth/passkey';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

import { useFactors } from './factorsApi';
import { failureCode } from './nameError';
import { PasskeySection } from './PasskeySection';
import { useReauthentication } from './useReauthentication';

/** Second factors of the account: its passkeys. `PendingRecoveryCodes` shows the codes. */
export function SecurityScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const { address } = useServerAddress();
  const factors = useFactors();
  const { guard, dialog } = useReauthentication(
    (factors.data?.passkeys.length ?? 0) > 0 && canUsePasskeys() && passkeyDomain(address) !== null,
  );
  const isServerUnsupported =
    factors.isError && failureCode(factors.error) === 'server.unsupported';

  return (
    <>
      <Screen>
        <AppBar
          onBack={() => (router.canGoBack() ? router.back() : router.replace('/settings'))}
          backLabel={t('server.back.default')}
        />
        <ScreenTitle size="sm">{t('security.title.default')}</ScreenTitle>
        <Text>{t('security.intro.default')}</Text>
        {factors.isPending ? <Loading label={t('security.loading.default')} /> : null}
        {isServerUnsupported ? <FormMessage>{t('security.serverUnsupported')}</FormMessage> : null}
        {factors.isError && !isServerUnsupported && !factors.data ? (
          <LoadError code={failureCode(factors.error)} onRetry={() => void factors.refetch()} />
        ) : null}
        {factors.data ? <PasskeySection factors={factors.data} guard={guard} /> : null}
      </Screen>
      {dialog}
    </>
  );
}

import { PageHeader } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { PasskeySection } from '@/features/security/PasskeySection';
import { useFactors } from '@/features/security/useFactors';
import { useReauthentication } from '@/features/security/useReauthentication';
import { errorMessage } from '@/i18n/errorMessage';

/**
 * Second factors of the account, at `/settings/security`. Each kind of factor has its own section;
 * they share the re-authentication dialog. Recovery codes are shown by {@link PendingRecoveryCodes}.
 */
export function SecurityPage() {
  const { t } = useTranslation();
  const factors = useFactors();
  const { guard, dialog } = useReauthentication((factors.data?.passkeys.length ?? 0) > 0);
  usePageTitle(t('security.title.default'));

  return (
    <>
      <PageHeader title={t('security.title.default')} intro={t('security.intro.default')} />
      {factors.isPending && <Loading>{t('security.loading.default')}</Loading>}
      {factors.isError && !factors.data && (
        <RetryAlert isRetrying={factors.isFetching} onRetry={factors.refetch}>
          {errorMessage(t, factors.error.message)}
        </RetryAlert>
      )}
      {factors.data && <PasskeySection factors={factors.data} guard={guard} />}
      {dialog}
    </>
  );
}

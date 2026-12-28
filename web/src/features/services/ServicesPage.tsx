import { CardGrid, PageHeader, Text } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { ConnectionResult } from '@/features/services/ConnectionResult';
import { ServiceCard } from '@/features/services/ServiceCard';
import { useCatalog } from '@/features/services/useCatalog';
import { useConnections } from '@/features/services/useConnections';
import { errorMessage } from '@/i18n/errorMessage';

/** Catalogue of the services, at `/services`. */
export function ServicesPage() {
  const { t } = useTranslation();
  const catalog = useCatalog();
  const connections = useConnections();
  usePageTitle(t('services.title.default'));

  return (
    <>
      <PageHeader title={t('services.title.default')} intro={t('services.intro.default')} />
      <ConnectionResult services={catalog.data} connections={connections.data} />
      {catalog.isPending && <Loading>{t('session.loading.default')}</Loading>}
      {catalog.isError && (
        <RetryAlert isRetrying={catalog.isFetching} onRetry={catalog.refetch}>
          {errorMessage(t, catalog.error.message)}
        </RetryAlert>
      )}
      {catalog.isSuccess && connections.isError && (
        <RetryAlert isRetrying={connections.isFetching} onRetry={connections.refetch}>
          {t('services.connections.error')}
        </RetryAlert>
      )}
      {catalog.data?.length === 0 && (
        <div role="status">
          <Text>{t('services.empty.default')}</Text>
        </div>
      )}
      {catalog.data && catalog.data.length > 0 && (
        <CardGrid label={t('services.title.default')}>
          {catalog.data.map((service) => (
            <ServiceCard key={service.id} service={service} connections={connections.data} />
          ))}
        </CardGrid>
      )}
    </>
  );
}

import { useTranslation } from 'react-i18next';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { ConnectionResult } from '@/features/services/ConnectionResult';
import { ServiceCard } from '@/features/services/ServiceCard';
import styles from '@/features/services/ServicesPage.module.css';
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
      <h1 tabIndex={-1}>{t('services.title.default')}</h1>
      <p>{t('services.intro.default')}</p>
      <ConnectionResult services={catalog.data} connections={connections.data} />
      {catalog.isPending && <p role="status">{t('session.loading.default')}</p>}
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
      {catalog.data?.length === 0 && <p role="status">{t('services.empty.default')}</p>}
      {catalog.data && catalog.data.length > 0 && (
        <ul className={styles.services}>
          {catalog.data.map((service) => (
            <li key={service.id}>
              <ServiceCard service={service} connections={connections.data} />
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

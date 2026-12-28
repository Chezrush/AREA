import { PageHeader } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { BuilderForm } from '@/features/builder/BuilderForm';
import { useCatalog } from '@/features/services/useCatalog';
import { errorMessage } from '@/i18n/errorMessage';

/** Page that composes a new workflow, at `/workflows/new`. */
export function BuilderPage() {
  const { t } = useTranslation();
  const catalog = useCatalog();
  usePageTitle(t('builder.title.default'));

  return (
    <>
      <PageHeader
        title={t('builder.title.default')}
        intro={t('builder.intro.default')}
        size="page"
      />
      {catalog.isPending && <Loading>{t('session.loading.default')}</Loading>}
      {catalog.isError && (
        <RetryAlert isRetrying={catalog.isFetching} onRetry={catalog.refetch}>
          {errorMessage(t, catalog.error.message)}
        </RetryAlert>
      )}
      {catalog.data && <BuilderForm services={catalog.data} />}
    </>
  );
}

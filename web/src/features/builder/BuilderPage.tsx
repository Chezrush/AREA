import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RetryAlert } from '@/components/RetryAlert';
import { usePageTitle } from '@/components/usePageTitle';
import { EMPTY_DRAFT } from '@/features/builder/draft';
import { WorkflowSteps } from '@/features/builder/WorkflowSteps';
import { useCatalog } from '@/features/services/useCatalog';
import { errorMessage } from '@/i18n/errorMessage';

/** Page that composes a new workflow, at `/workflows/new`. */
export function BuilderPage() {
  const { t } = useTranslation();
  const catalog = useCatalog();
  const [draft, setDraft] = useState(EMPTY_DRAFT);
  usePageTitle(t('builder.title.default'));

  return (
    <>
      <h1 tabIndex={-1}>{t('builder.title.default')}</h1>
      <p>{t('builder.intro.default')}</p>
      {catalog.isPending && <p role="status">{t('session.loading.default')}</p>}
      {catalog.isError && (
        <RetryAlert isRetrying={catalog.isFetching} onRetry={catalog.refetch}>
          {errorMessage(t, catalog.error.message)}
        </RetryAlert>
      )}
      {catalog.data && <WorkflowSteps services={catalog.data} draft={draft} onChange={setDraft} />}
    </>
  );
}

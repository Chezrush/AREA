import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ButtonLink } from '@/components/ButtonLink';
import { focusOnMount } from '@/components/focusOnMount';
import { RetryAlert } from '@/components/RetryAlert';
import { ShowMore } from '@/components/ShowMore';
import { usePageTitle } from '@/components/usePageTitle';
import { useCatalog } from '@/features/services/useCatalog';
import { SavedMessage } from '@/features/workflows/SavedMessage';
import { useWorkflows } from '@/features/workflows/useWorkflows';
import { WorkflowItem } from '@/features/workflows/WorkflowItem';
import styles from '@/features/workflows/WorkflowsPage.module.css';
import { errorMessage } from '@/i18n/errorMessage';

/** List of the workflows of the user, at `/workflows`. */
export function WorkflowsPage() {
  const { t } = useTranslation();
  const list = useWorkflows();
  const catalog = useCatalog();
  const [added, setAdded] = useState<string>();
  usePageTitle(t('workflows.title.default'));

  const workflows = list.data?.pages.flatMap(({ items }) => items);

  return (
    <>
      <h1 tabIndex={-1}>{t('workflows.title.default')}</h1>
      <SavedMessage />
      <p>
        <ButtonLink to="/workflows/new">{t('builder.title.default')}</ButtonLink>
      </p>
      {(list.isPending || catalog.isPending) && (
        <p role="status">{t('workflows.loading.default')}</p>
      )}
      {list.isError && !workflows && (
        <RetryAlert isRetrying={list.isFetching} onRetry={list.refetch}>
          {errorMessage(t, list.error.message)}
        </RetryAlert>
      )}
      {workflows?.length === 0 && <p role="status">{t('workflows.empty.default')}</p>}
      {workflows && workflows.length > 0 && !catalog.isPending && (
        <>
          <ul className={styles.workflows}>
            {workflows.map((workflow) => (
              <li key={workflow.id}>
                <WorkflowItem
                  workflow={workflow}
                  services={catalog.data ?? []}
                  nameRef={workflow.id === added ? focusOnMount : undefined}
                />
              </li>
            ))}
          </ul>
          <ShowMore list={list} onAdded={setAdded} />
        </>
      )}
    </>
  );
}

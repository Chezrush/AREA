import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { ButtonLink } from '@/components/ButtonLink';
import { focusOnMount } from '@/components/focusOnMount';
import { RetryAlert } from '@/components/RetryAlert';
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
  const [firstAdded, setFirstAdded] = useState<number>();
  usePageTitle(t('workflows.title.default'));

  const workflows = list.data?.pages.flatMap(({ items }) => items);

  function showMore(count: number) {
    // The button goes away with the last page: focus moves to the first workflow added.
    setFirstAdded(count);
    list.fetchNextPage();
  }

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
            {workflows.map((workflow, index) => (
              <li key={workflow.id}>
                <WorkflowItem
                  workflow={workflow}
                  services={catalog.data ?? []}
                  nameRef={index === firstAdded ? focusOnMount : undefined}
                />
              </li>
            ))}
          </ul>
          {list.isFetchNextPageError && <Alert>{errorMessage(t, list.error.message)}</Alert>}
          {list.hasNextPage && (
            <p>
              <Button
                variant="secondary"
                isPending={list.isFetchingNextPage}
                pendingLabel={t('workflows.more.pending')}
                onPress={() => showMore(workflows.length)}
              >
                {t('workflows.more.default')}
              </Button>
            </p>
          )}
        </>
      )}
    </>
  );
}

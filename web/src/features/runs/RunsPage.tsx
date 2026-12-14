import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, useParams } from 'react-router';
import { focusOnMount } from '@/components/focusOnMount';
import { RetryAlert } from '@/components/RetryAlert';
import { ShowMore } from '@/components/ShowMore';
import { usePageTitle } from '@/components/usePageTitle';
import { RunItem } from '@/features/runs/RunItem';
import styles from '@/features/runs/RunsPage.module.css';
import { useRuns, useWorkflow } from '@/features/runs/useRuns';
import { useCatalog } from '@/features/services/useCatalog';
import { errorMessage } from '@/i18n/errorMessage';

/** What a workflow did, at `/workflows/<id>/runs`. */
export function RunsPage() {
  const { t } = useTranslation();
  const { workflowId = '' } = useParams();
  const workflow = useWorkflow(workflowId);
  const list = useRuns(workflowId);
  const catalog = useCatalog();
  const [added, setAdded] = useState<string>();
  const title = workflow.data
    ? t('runs.title.named', { name: workflow.data.name })
    : t('runs.title.default');
  usePageTitle(title);

  const runs = list.data?.pages.flatMap(({ items }) => items);

  return (
    <>
      <h1 tabIndex={-1} className={styles.title}>
        {title}
      </h1>
      <p>
        <Link to="/workflows">{t('runs.back.default')}</Link>
      </p>
      {list.isPending && <p role="status">{t('runs.loading.default')}</p>}
      {list.isError && !runs && (
        <RetryAlert isRetrying={list.isFetching} onRetry={list.refetch}>
          {errorMessage(t, list.error.message)}
        </RetryAlert>
      )}
      {runs && <p>{t(runs.length > 0 ? 'runs.intro.default' : 'runs.empty.default')}</p>}
      {runs && runs.length > 0 && (
        <ul className={styles.runs}>
          {runs.map((run) => (
            <li key={run.id}>
              <RunItem
                run={run}
                services={catalog.data ?? []}
                buttonRef={run.id === added ? focusOnMount : undefined}
              />
            </li>
          ))}
        </ul>
      )}
      <ShowMore list={list} onAdded={setAdded} />
    </>
  );
}

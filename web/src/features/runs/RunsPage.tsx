import { PageHeader, Text } from '@area/ui';
import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useParams } from 'react-router';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { ShowMore } from '@/components/ShowMore';
import { usePageTitle } from '@/components/usePageTitle';
import { RunItem } from '@/features/runs/RunItem';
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
  const addedItem = useRef<HTMLLIElement>(null);
  const title = workflow.data
    ? t('runs.title.named', { name: workflow.data.name })
    : t('runs.title.default');
  usePageTitle(title);

  // The button that adds a page may go away: focus moves to the first run added.
  useEffect(() => {
    if (added) addedItem.current?.querySelector('button')?.focus();
  }, [added]);

  const runs = list.data?.pages.flatMap(({ items }) => items);

  return (
    <>
      <PageHeader
        title={title}
        size="page"
        back={{ href: '/workflows', label: t('runs.back.default') }}
      />
      {list.isPending && <Loading>{t('runs.loading.default')}</Loading>}
      {list.isError && !runs && (
        <RetryAlert isRetrying={list.isFetching} onRetry={list.refetch}>
          {errorMessage(t, list.error.message)}
        </RetryAlert>
      )}
      {runs && <Text>{t(runs.length > 0 ? 'runs.intro.default' : 'runs.empty.default')}</Text>}
      {runs && runs.length > 0 && (
        <ul className="flex flex-col gap-3">
          {runs.map((run) => (
            <li key={run.id} ref={run.id === added ? addedItem : null}>
              <RunItem run={run} services={catalog.data ?? []} />
            </li>
          ))}
        </ul>
      )}
      <ShowMore list={list} onAdded={setAdded} />
    </>
  );
}

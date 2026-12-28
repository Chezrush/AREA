import { AreaStack, Button, PageHeader, Text, type Tone } from '@area/ui';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { ShowMore } from '@/components/ShowMore';
import { usePageTitle } from '@/components/usePageTitle';
import { useCatalog } from '@/features/services/useCatalog';
import { SavedMessage } from '@/features/workflows/SavedMessage';
import { useWorkflows } from '@/features/workflows/useWorkflows';
import { WorkflowItem } from '@/features/workflows/WorkflowItem';
import { errorMessage } from '@/i18n/errorMessage';

/** Colours of the blocks in turn: two alike that touch would look like one. */
const TONES: Tone[] = ['mandarine', 'curacao', 'litchi', 'pistache'];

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
      <PageHeader
        title={t('workflows.title.default')}
        actions={
          <Button size="sm" icon={Plus} label={t('builder.title.default')} href="/workflows/new" />
        }
      />
      <SavedMessage />
      {(list.isPending || catalog.isPending) && <Loading>{t('workflows.loading.default')}</Loading>}
      {list.isError && !workflows && (
        <RetryAlert isRetrying={list.isFetching} onRetry={list.refetch}>
          {errorMessage(t, list.error.message)}
        </RetryAlert>
      )}
      {workflows?.length === 0 && (
        <div role="status">
          <Text>{t('workflows.empty.default')}</Text>
        </div>
      )}
      {workflows && workflows.length > 0 && !catalog.isPending && (
        <>
          <AreaStack label={t('workflows.title.default')}>
            {workflows.map((workflow, index) => (
              <WorkflowItem
                key={workflow.id}
                workflow={workflow}
                services={catalog.data ?? []}
                tone={TONES[index % TONES.length] ?? 'mandarine'}
                hasFocus={workflow.id === added}
              />
            ))}
          </AreaStack>
          <ShowMore list={list} onAdded={setAdded} />
        </>
      )}
    </>
  );
}

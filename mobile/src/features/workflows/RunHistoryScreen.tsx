import { RunList, RunRow, runStatus, StatusBadge, Text } from '@area/ui-native';
import { Stack } from 'expo-router';
import { useTranslation } from 'react-i18next';

import { LoadError, Loading } from '@/components/QueryStates';
import { Screen } from '@/components/Screen';

import { nodeName, useCatalogue, useRuns, useWorkflow } from './runsApi';
import { errorCode } from './workflowsApi';

/** Props of {@link RunHistoryScreen}. */
export interface RunHistoryScreenProps {
  workflowId: string;
}

/** What a workflow did: each run with its status in text, its date and the node that failed. */
export function RunHistoryScreen({ workflowId }: RunHistoryScreenProps) {
  const { t, i18n } = useTranslation();
  const workflow = useWorkflow(workflowId);
  const runs = useRuns(workflowId);
  const catalogue = useCatalogue();
  const language = i18n.language === 'fr' ? 'fr' : 'en';
  const date = new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeStyle: 'short' });

  return (
    <Screen
      hasHeader
      refresh={{ isRefreshing: runs.isRefetching, onRefresh: () => void runs.refetch() }}
    >
      <Stack.Screen options={{ title: workflow.data?.name ?? t('runs.title.default') }} />
      {runs.isPending ? (
        <Loading label={t('runs.loading.default')} />
      ) : runs.isError ? (
        <LoadError code={errorCode(runs.error)} onRetry={() => void runs.refetch()} />
      ) : runs.data.length === 0 ? (
        <Text isCentered>{t('runs.empty.default')}</Text>
      ) : (
        <RunList label={t('runs.title.default')}>
          {runs.data.map((run) => (
            <RunRow
              key={run.id}
              title={t('runs.startedAt.default', {
                date: date.format(new Date(run.startedAt ?? run.createdAt)),
              })}
              status={
                <StatusBadge {...runStatus[run.status]} label={t(`runs.status.${run.status}`)} />
              }
              {...(run.failedNodeId && {
                detail: t('runs.failedAt.default', {
                  node: nodeName(run.failedNodeId, workflow.data?.graph, catalogue.data, language),
                }),
              })}
            />
          ))}
        </RunList>
      )}
    </Screen>
  );
}

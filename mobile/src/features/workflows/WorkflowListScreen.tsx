import { Button, FormMessage, Link, List, ListRow, Switch, Text } from '@area/ui-native';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';

import { LoadError, Loading } from '@/components/QueryStates';
import { Screen } from '@/components/Screen';
import { errorMessage } from '@/i18n/errorMessage';

import { errorCode, useSetWorkflowEnabled, useWorkflows } from './workflowsApi';

/** The user's workflows with their state, a switch to enable or disable each one. No building here. */
export function WorkflowListScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const workflows = useWorkflows();
  const toggle = useSetWorkflowEnabled();
  const items = workflows.data?.pages.flatMap((page) => page.items) ?? [];
  const failedToggle = toggle.isError
    ? items.find((workflow) => workflow.id === toggle.variables?.id)
    : undefined;

  return (
    <Screen
      hasHeader
      banner={
        failedToggle ? (
          <FormMessage>
            {t('workflows.toggleFailed.default', {
              name: failedToggle.name,
              reason: errorMessage(t, errorCode(toggle.error)),
            })}
          </FormMessage>
        ) : null
      }
      refresh={{
        isRefreshing: workflows.isRefetching,
        onRefresh: () => void workflows.refetch(),
      }}
    >
      <Stack.Screen
        options={{
          title: t('workflows.title.default'),
          headerRight: () => (
            <Link href="/settings" onPress={() => router.push('/settings')}>
              {t('settings.open.default')}
            </Link>
          ),
        }}
      />
      {workflows.isPending ? (
        <Loading label={t('workflows.loading.default')} />
      ) : workflows.isError ? (
        <LoadError code={errorCode(workflows.error)} onRetry={() => void workflows.refetch()} />
      ) : items.length === 0 ? (
        <Text isCentered>{t('workflows.empty.default')}</Text>
      ) : (
        <List label={t('workflows.title.default')}>
          {items.map((workflow) => (
            <ListRow
              key={workflow.id}
              title={workflow.name}
              subtitle={t(
                workflow.enabled ? 'workflows.state.enabled' : 'workflows.state.disabled',
              )}
              onPress={() =>
                router.push({ pathname: '/workflows/[id]', params: { id: workflow.id } })
              }
              trailing={
                <Switch
                  label={t('workflows.toggle.label', { name: workflow.name })}
                  isSelected={workflow.enabled}
                  onChange={(enabled) => toggle.mutate({ id: workflow.id, enabled })}
                />
              }
            />
          ))}
        </List>
      )}
      {workflows.hasNextPage && !workflows.isError ? (
        <Button
          label={t('workflows.more.default')}
          variant="soft"
          isFullWidth
          isPending={workflows.isFetchingNextPage}
          pendingLabel={t('workflows.more.pending')}
          onPress={() => void workflows.fetchNextPage()}
        />
      ) : null}
    </Screen>
  );
}

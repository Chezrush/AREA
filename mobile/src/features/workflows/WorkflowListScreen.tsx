import type { Schema } from '@area/api-client';
import { Stack, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import {
  ActivityIndicator,
  FlatList,
  Pressable,
  RefreshControl,
  StyleSheet,
  Switch,
  Text,
  View,
} from 'react-native';
import { errorCode } from '@/api/ApiError';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';
import { useSetWorkflowEnabled, useWorkflows } from './workflowsApi';

type Workflow = Schema<'Workflow'>;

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
    <View style={styles.screen}>
      <Stack.Screen
        options={{
          title: t('workflows.title.default'),
          headerRight: () => (
            <Pressable
              accessibilityRole="button"
              onPress={() => router.push('/settings')}
              style={styles.headerButton}
            >
              <Text style={styles.headerButtonText}>{t('settings.open.default')}</Text>
            </Pressable>
          ),
        }}
      />
      {failedToggle ? (
        <View style={styles.banner}>
          <Alert>
            {t('workflows.toggleFailed.default', {
              name: failedToggle.name,
              reason: errorMessage(t, errorCode(toggle.error)),
            })}
          </Alert>
        </View>
      ) : null}
      {workflows.isPending ? (
        <View style={styles.centered} accessible accessibilityLiveRegion="polite">
          <ActivityIndicator color={tokens.colorPrimary} importantForAccessibility="no" />
          <Text style={styles.text}>{t('workflows.loading.default')}</Text>
        </View>
      ) : workflows.isError ? (
        <View style={styles.centered}>
          <Alert>{errorMessage(t, errorCode(workflows.error))}</Alert>
          <Button onPress={() => void workflows.refetch()}>{t('workflows.retry.default')}</Button>
        </View>
      ) : (
        <FlatList
          data={items}
          keyExtractor={(workflow) => workflow.id}
          contentContainerStyle={styles.list}
          refreshControl={
            <RefreshControl
              refreshing={workflows.isRefetching}
              onRefresh={() => void workflows.refetch()}
            />
          }
          ListEmptyComponent={<Text style={styles.text}>{t('workflows.empty.default')}</Text>}
          renderItem={({ item }) => (
            <WorkflowRow
              workflow={item}
              onOpen={() => router.push({ pathname: '/workflows/[id]', params: { id: item.id } })}
              onToggle={(enabled) => toggle.mutate({ id: item.id, enabled })}
            />
          )}
          ListFooterComponent={
            workflows.hasNextPage ? (
              <Button
                onPress={() => void workflows.fetchNextPage()}
                isPending={workflows.isFetchingNextPage}
                pendingLabel={t('workflows.more.pending')}
              >
                {t('workflows.more.default')}
              </Button>
            ) : undefined
          }
        />
      )}
    </View>
  );
}

/** One workflow: its name and state in text, and the switch. Opening it shows its history. */
function WorkflowRow({
  workflow,
  onOpen,
  onToggle,
}: {
  workflow: Workflow;
  onOpen: () => void;
  onToggle: (enabled: boolean) => void;
}) {
  const { t } = useTranslation();
  const state = t(workflow.enabled ? 'workflows.state.enabled' : 'workflows.state.disabled');

  return (
    <View style={styles.row}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`${workflow.name}, ${state}`}
        onPress={onOpen}
        style={styles.rowText}
      >
        <Text style={styles.name}>{workflow.name}</Text>
        <Text style={styles.state}>{state}</Text>
      </Pressable>
      <Switch
        accessibilityLabel={t('workflows.toggle.label', { name: workflow.name })}
        value={workflow.enabled}
        onValueChange={onToggle}
        trackColor={{ false: tokens.colorTextMuted, true: tokens.colorPrimary }}
        thumbColor={tokens.colorBackground}
        style={styles.switch}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: tokens.colorBackground },
  banner: { padding: tokens.space4, paddingBottom: 0 },
  centered: { flex: 1, gap: tokens.space4, padding: tokens.space4, justifyContent: 'center' },
  list: { gap: tokens.space3, padding: tokens.space4 },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd, textAlign: 'center' },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: tokens.space3,
    paddingHorizontal: tokens.space3,
    borderWidth: 1,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusMd,
    backgroundColor: tokens.colorBackground,
  },
  rowText: {
    flex: 1,
    minHeight: tokens.targetMin,
    paddingVertical: tokens.space3,
    gap: tokens.space1,
  },
  name: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontWeight: '600' },
  state: { color: tokens.colorTextMuted, fontSize: tokens.fontSizeSm },
  switch: { minHeight: tokens.targetMin, minWidth: tokens.targetMin },
  headerButton: {
    minHeight: tokens.targetMin,
    justifyContent: 'center',
    paddingHorizontal: tokens.space2,
  },
  headerButtonText: { color: tokens.colorPrimary, fontSize: tokens.fontSizeMd },
});

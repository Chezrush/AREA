import type { Schema } from '@area/api-client';
import { Stack } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { ActivityIndicator, FlatList, RefreshControl, StyleSheet, Text, View } from 'react-native';

import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { errorMessage } from '@/i18n/errorMessage';
import { tokens } from '@/theme/tokens';

import { nodeName, useCatalogue, useRuns, useWorkflow } from './runsApi';
import { errorCode } from './workflowsApi';

type Run = Schema<'Run'>;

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

  const describe = (run: Run) => {
    const status = t(`runs.status.${run.status}`);
    return {
      status,
      date: date.format(new Date(run.startedAt ?? run.createdAt)),
      failedAt: run.failedNodeId
        ? nodeName(run.failedNodeId, workflow.data?.graph, catalogue.data, language)
        : null,
    };
  };

  return (
    <View style={styles.screen}>
      <Stack.Screen options={{ title: workflow.data?.name ?? t('runs.title.default') }} />
      {runs.isPending ? (
        <View style={styles.centered} accessible accessibilityLiveRegion="polite">
          <ActivityIndicator color={tokens.colorPrimary} importantForAccessibility="no" />
          <Text style={styles.text}>{t('runs.loading.default')}</Text>
        </View>
      ) : runs.isError ? (
        <View style={styles.centered}>
          <Alert>{errorMessage(t, errorCode(runs.error))}</Alert>
          <Button onPress={() => void runs.refetch()}>{t('workflows.retry.default')}</Button>
        </View>
      ) : (
        <FlatList
          data={runs.data}
          keyExtractor={(run) => run.id}
          contentContainerStyle={styles.list}
          refreshControl={
            <RefreshControl refreshing={runs.isRefetching} onRefresh={() => void runs.refetch()} />
          }
          ListEmptyComponent={<Text style={styles.text}>{t('runs.empty.default')}</Text>}
          renderItem={({ item }) => {
            const run = describe(item);
            return (
              <View accessible style={styles.run}>
                <Text style={styles.status}>
                  {item.status === 'failed' ? '⚠ ' : ''}
                  {run.status}
                </Text>
                <Text style={styles.detail}>{t('runs.startedAt.default', { date: run.date })}</Text>
                {run.failedAt ? (
                  <Text style={styles.detail}>
                    {t('runs.failedAt.default', { node: run.failedAt })}
                  </Text>
                ) : null}
              </View>
            );
          }}
        />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: tokens.colorBackground },
  centered: { flex: 1, gap: tokens.space4, padding: tokens.space4, justifyContent: 'center' },
  list: { gap: tokens.space3, padding: tokens.space4 },
  text: { color: tokens.colorText, fontSize: tokens.fontSizeMd, textAlign: 'center' },
  run: {
    gap: tokens.space1,
    padding: tokens.space3,
    borderWidth: 1,
    borderColor: tokens.colorTextMuted,
    borderRadius: tokens.radiusMd,
  },
  status: { color: tokens.colorText, fontSize: tokens.fontSizeMd, fontWeight: '600' },
  detail: { color: tokens.colorText, fontSize: tokens.fontSizeSm },
});

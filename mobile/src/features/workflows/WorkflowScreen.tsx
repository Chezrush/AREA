import {
  AppBar,
  Button,
  FlowChain,
  FormMessage,
  Heading,
  HeroPanel,
  RunList,
  RunRow,
  runStatus,
  ScreenTitle,
  ServiceDrop,
  StatusBadge,
  StepList,
  Switch,
  Text,
  useTheme,
} from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { CircleCheck, CirclePause, ExternalLink, Unplug } from 'lucide-react-native';
import { useTranslation } from 'react-i18next';
import { Linking, RefreshControl, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { LoadError, Loading } from '@/components/QueryStates';
import { Screen } from '@/components/Screen';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { brokenService } from '@/features/services/brokenService';
import { useConnections } from '@/features/services/useConnections';
import { errorMessage } from '@/i18n/errorMessage';

import { byDay, startOf } from './days';
import { nodeName, useCatalogue, useRuns, useWorkflow } from './runsApi';
import { chainOf, workflowSteps } from './steps';
import { errorCode, useSetWorkflowEnabled, useWorkflowTone } from './workflowsApi';

/** Props of {@link WorkflowScreen}. */
export interface WorkflowScreenProps {
  workflowId: string;
}

/** One AREA: its state, its steps to read, and what it did, with the step that failed. */
export function WorkflowScreen({ workflowId }: WorkflowScreenProps) {
  const { t, i18n } = useTranslation();
  const { colors } = useTheme();
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { address } = useServerAddress();
  const workflow = useWorkflow(workflowId);
  const runs = useRuns(workflowId);
  const catalogue = useCatalogue();
  const connections = useConnections();
  const toggle = useSetWorkflowEnabled();
  const tone = useWorkflowTone(workflowId);
  const language = i18n.language === 'fr' ? 'fr' : 'en';
  const back = {
    onBack: () => (router.canGoBack() ? router.back() : router.replace('/')),
    backLabel: t('workflows.back.default'),
  };

  if (!workflow.data) {
    return (
      <Screen>
        <AppBar {...back} />
        {workflow.isError ? (
          <LoadError code={errorCode(workflow.error)} onRetry={() => void workflow.refetch()} />
        ) : (
          <Loading label={t('workflows.loading.default')} />
        )}
      </Screen>
    );
  }

  const { name, enabled, graph } = workflow.data;
  const steps = workflowSteps(graph, catalogue.data?.services ?? [], language, t);
  const lost = brokenService(
    steps.map(({ serviceId }) => serviceId),
    catalogue.data?.services ?? [],
    connections.data,
  );
  const broken = steps.find(({ serviceId }) => lost !== undefined && serviceId === lost)?.service;
  const state = broken
    ? { icon: Unplug, label: t('workflows.state.broken') }
    : enabled
      ? { icon: CircleCheck, label: t('workflows.state.enabled') }
      : { icon: CirclePause, label: t('workflows.state.disabled') };
  const mark = (id: string | undefined) => steps.find((step) => step.id === id)?.mark;
  const hour = new Intl.DateTimeFormat(language, {
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  });

  return (
    <HeroPanel
      color={broken ? 'grenadine' : tone}
      topInset={insets.top + space['2']}
      bottomInset={insets.bottom + space['5']}
      sideInset={Math.max(insets.left, insets.right)}
      refreshControl={
        <RefreshControl
          refreshing={runs.isRefetching}
          onRefresh={() => {
            void workflow.refetch();
            void runs.refetch();
            void connections.refetch();
          }}
          tintColor={colors.ink}
          colors={[colors.ink]}
          progressBackgroundColor={colors.s1}
        />
      }
      header={
        <>
          {/* The colour behind the system bar is light in both themes. */}
          <StatusBar style="dark" />
          <AppBar
            {...back}
            center={<StatusBadge kind="ink" {...state} />}
            trailing={
              <Switch
                label={t('workflows.toggle.label', { name })}
                isSelected={enabled}
                onChange={(isOn) => toggle.mutate({ id: workflowId, enabled: isOn })}
              />
            }
          />
          <ScreenTitle size="xs">{name}</ScreenTitle>
          <FlowChain {...chainOf(steps)} isOff={!enabled} />
        </>
      }
    >
      {toggle.isError ? (
        <FormMessage>
          {t('workflows.toggleFailed.default', {
            name,
            reason: errorMessage(t, errorCode(toggle.error)),
          })}
        </FormMessage>
      ) : null}
      {broken ? (
        <Button
          label={t('workflows.reconnect.default', { service: broken })}
          icon={ExternalLink}
          isFullWidth
          accessibilityHint={t('workflows.web.browser')}
          onPress={() => void Linking.openURL(`${address}/services`)}
        />
      ) : null}
      <Button
        label={t('workflows.web.open')}
        icon={ExternalLink}
        variant="line"
        isFullWidth
        accessibilityHint={t('workflows.web.browser')}
        onPress={() => void Linking.openURL(`${address}/workflows`)}
      />
      <Heading level={2}>{t('steps.title.default')}</Heading>
      <StepList
        label={t('steps.title.default')}
        steps={steps.map((step) => ({
          id: step.id,
          title: step.title,
          mark: <ServiceDrop {...step.mark} size="sm" />,
          ...(step.service !== undefined && { subtitle: step.service }),
          ...(step.note !== undefined && { note: step.note }),
        }))}
      />
      <Heading level={2}>{t('runs.title.default')}</Heading>
      {runs.isPending ? (
        <Loading label={t('runs.loading.default')} />
      ) : runs.isError ? (
        <LoadError code={errorCode(runs.error)} onRetry={() => void runs.refetch()} />
      ) : runs.data.length === 0 ? (
        <Text tone="muted">{t('runs.empty.default')}</Text>
      ) : (
        byDay(runs.data, language, t).map(({ day, runs: ofDay }) => (
          <RunList key={day} title={day}>
            {ofDay.map((run) => {
              const at = mark(run.failedNodeId ?? steps[0]?.id);
              return (
                <RunRow
                  key={run.id}
                  time={hour.format(startOf(run))}
                  title={steps[0]?.title ?? name}
                  status={
                    <StatusBadge
                      {...runStatus[run.status]}
                      label={t(`runs.status.${run.status}`)}
                    />
                  }
                  {...(at && { mark: <ServiceDrop {...at} size="sm" /> })}
                  {...(run.failedNodeId && {
                    detail: t('runs.failedAt.default', {
                      node: nodeName(run.failedNodeId, graph, catalogue.data, language),
                    }),
                  })}
                />
              );
            })}
          </RunList>
        ))
      )}
      <View style={{ flex: 1 }} />
    </HeroPanel>
  );
}

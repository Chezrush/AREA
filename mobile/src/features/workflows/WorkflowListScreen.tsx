import {
  AreaCard,
  AreaStack,
  Button,
  EmptyState,
  FlowChain,
  FormMessage,
  Icon,
  Link,
  Logo,
  Notice,
  ScreenTitle,
  StatusBadge,
  Switch,
  Text,
  ToolButton,
} from '@area/ui-native';
import { space } from '@area/ui-tokens';
import { useRouter } from 'expo-router';
import {
  CircleCheck,
  CirclePause,
  ExternalLink,
  Monitor,
  RefreshCw,
  Unplug,
  User,
} from 'lucide-react-native';
import { useTranslation } from 'react-i18next';
import { Linking, View } from 'react-native';

import { LoadError, Loading } from '@/components/QueryStates';
import { Screen } from '@/components/Screen';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { useConnections } from '@/features/services/useConnections';
import { errorMessage } from '@/i18n/errorMessage';

import { useCatalogue } from './runsApi';
import { chainOf, workflowSteps } from './steps';
import { toneAt } from './tones';
import { errorCode, useSetWorkflowEnabled, useWorkflows } from './workflowsApi';

/** The user's AREAs with their state, a switch to turn each one on or off. No building here. */
export function WorkflowListScreen() {
  const { t, i18n } = useTranslation();
  const language = i18n.language === 'fr' ? 'fr' : 'en';
  const router = useRouter();
  const { address } = useServerAddress();
  const workflows = useWorkflows();
  const catalogue = useCatalogue();
  const connections = useConnections();
  const toggle = useSetWorkflowEnabled();
  const web = `${address}/workflows`;

  const lost = connections.data?.filter(({ status }) => status === 'needs_reauth') ?? [];
  const items = (workflows.data?.pages.flatMap((page) => page.items) ?? []).map(
    (workflow, index) => {
      const steps = workflowSteps(workflow.graph, catalogue.data?.services ?? [], language, t);
      const broken = steps.find((step) =>
        lost.some(({ serviceId }) => serviceId === step.serviceId),
      );
      return { ...workflow, steps, tone: toneAt(index), brokenService: broken?.service };
    },
  );
  const needing = items.filter(({ brokenService }) => brokenService !== undefined).length;
  // What needs someone comes first.
  const sorted = [...items].sort((a, b) => Number(!a.brokenService) - Number(!b.brokenService));
  const failedToggle = toggle.isError
    ? items.find((workflow) => workflow.id === toggle.variables?.id)
    : undefined;
  // What was read before is kept when the server stops answering.
  const isStale = workflows.isError && items.length > 0;

  const title = () => {
    if (needing > 0) {
      return t(needing === 1 ? 'workflows.needs.one' : 'workflows.needs.other', { count: needing });
    }
    // Nothing is said to be fine before it is known.
    return connections.isSuccess && !isStale
      ? t('workflows.allGood.default')
      : t('workflows.title.default');
  };

  return (
    <Screen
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
        onRefresh: () => {
          void workflows.refetch();
          void connections.refetch();
        },
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
        <Logo />
        <ToolButton
          icon={User}
          aria-label={t('settings.open.default')}
          onPress={() => router.push('/settings')}
        />
      </View>
      {workflows.isPending ? (
        <Loading label={t('workflows.loading.default')} />
      ) : workflows.isError && items.length === 0 ? (
        <LoadError code={errorCode(workflows.error)} onRetry={() => void workflows.refetch()} />
      ) : items.length === 0 ? (
        <>
          <ScreenTitle>{t('workflows.none.default')}</ScreenTitle>
          <EmptyState
            title={t('workflows.empty.title')}
            body={t('workflows.empty.default')}
            action={
              <Button
                label={t('workflows.web.open')}
                icon={ExternalLink}
                isFullWidth
                accessibilityHint={t('workflows.web.browser')}
                onPress={() => void Linking.openURL(web)}
              />
            }
          />
        </>
      ) : (
        <>
          <ScreenTitle size={needing > 0 ? 'md' : 'lg'}>{title()}</ScreenTitle>
          {isStale ? (
            <Notice
              kind="warning"
              title={t('workflows.stale.default')}
              body={errorMessage(t, errorCode(workflows.error))}
              action={
                <Button
                  label={t('workflows.retry.default')}
                  icon={RefreshCw}
                  size="sm"
                  variant="soft"
                  isPending={workflows.isFetching}
                  pendingLabel={t('workflows.more.pending')}
                  onPress={() => void workflows.refetch()}
                />
              }
            />
          ) : null}
          <AreaStack label={t('workflows.title.default')} isStale={isStale}>
            {sorted.map(({ id, name, enabled, steps, tone, brokenService }) => {
              const badge = brokenService
                ? ({ kind: 'bad', icon: Unplug, label: t('workflows.state.broken') } as const)
                : enabled
                  ? ({
                      kind: 'ok',
                      icon: CircleCheck,
                      label: t('workflows.state.enabled'),
                    } as const)
                  : ({
                      kind: 'neutral',
                      icon: CirclePause,
                      label: t('workflows.state.disabled'),
                    } as const);
              return (
                <AreaCard
                  key={id}
                  name={name}
                  tone={tone}
                  onPress={() => router.push({ pathname: '/workflows/[id]', params: { id } })}
                  isPaused={!enabled}
                  needsAction={brokenService !== undefined}
                  chain={
                    <FlowChain
                      {...chainOf(steps)}
                      isOff={!enabled}
                      isDisconnected={brokenService !== undefined && steps.length === 2}
                    />
                  }
                  status={<StatusBadge {...badge} />}
                  actions={
                    <Switch
                      label={t('workflows.toggle.label', { name })}
                      isSelected={enabled}
                      isDisabled={isStale}
                      onChange={(isOn) => toggle.mutate({ id, enabled: isOn })}
                    />
                  }
                  {...(brokenService !== undefined && {
                    callToAction: (
                      <Button
                        label={t('workflows.reconnect.default', { service: brokenService })}
                        icon={ExternalLink}
                        variant="cassis"
                        isFullWidth
                        accessibilityHint={t('workflows.web.browser')}
                        onPress={() => void Linking.openURL(`${address}/services`)}
                      />
                    ),
                  })}
                />
              );
            })}
          </AreaStack>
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
          <View style={{ flexDirection: 'row', gap: space['3'], paddingTop: space['5'] }}>
            <Icon icon={Monitor} size="sm" />
            <View style={{ flex: 1 }}>
              <Text variant="label" tone="muted">
                {t('workflows.web.before')}{' '}
                <Link href={web} isInline external newTabLabel={t('workflows.web.browser')}>
                  {address?.replace(/^https?:\/\//, '')}
                </Link>{' '}
                {t('workflows.web.after')}
              </Text>
            </View>
          </View>
        </>
      )}
    </Screen>
  );
}

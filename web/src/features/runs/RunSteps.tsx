import type { Schema } from '@area/api-client';
import { FormMessage, RunTimeline, ServiceDrop, Text } from '@area/ui';
import { Split, UserCheck } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Loading } from '@/components/Loading';
import { RetryAlert } from '@/components/RetryAlert';
import { useRun } from '@/features/runs/useRuns';
import { ServiceMark } from '@/features/services/ServiceMark';
import { useComponentName } from '@/features/services/useComponentName';
import { errorMessage } from '@/i18n/errorMessage';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface RunStepsProps {
  runId: string;
  services: Schema<'Service'>[];
}

/** Steps that a run went through, with the result of each one and the reason of a failure. */
export function RunSteps({ runId, services }: RunStepsProps) {
  const { t } = useTranslation();
  const run = useRun(runId);
  const nameOf = useComponentName(services);
  const localized = useLocalizedText();

  if (run.isPending) return <Loading>{t('session.loading.default')}</Loading>;
  if (!run.data) {
    return (
      <RetryAlert isRetrying={run.isFetching} onRetry={run.refetch}>
        {errorMessage(t, run.error.message)}
      </RetryAlert>
    );
  }

  const { steps = [], errorCode } = run.data;
  const describe = ({ kind, serviceId, componentId, branch }: Schema<'RunStep'>) => {
    if (kind === 'review') return undefined;
    if (kind !== 'condition') {
      return nameOf(kind === 'trigger' ? 'actions' : 'reactions', serviceId, componentId);
    }
    return branch && t(branch === 'true' ? 'builder.branch.yes' : 'builder.branch.no');
  };
  const markOf = ({ kind, serviceId = '' }: Schema<'RunStep'>) => {
    if (kind === 'condition') return <ServiceDrop mark="" icon={Split} color="litchi" />;
    if (kind === 'review') return <ServiceDrop mark="" icon={UserCheck} color="curacao" />;
    const service = services.find(({ id }) => id === serviceId);
    const name = service ? localized(service.name) : serviceId;
    return <ServiceMark serviceId={serviceId} name={name} size="md" />;
  };
  // A run can fail outside the steps that the server lists.
  const isExplained = steps.some((step) => step.errorCode);

  return (
    <div className="flex flex-col gap-4">
      <RunTimeline
        label={t('runs.title.default')}
        steps={steps.map((step) => {
          const subtitle = describe(step);
          const state =
            step.kind === 'review' && step.status === 'running' ? 'suspended' : step.status;
          return {
            id: step.nodeId,
            title: t(`runs.step.${step.kind}`),
            mark: markOf(step),
            state,
            stateLabel: t(`runs.status.${state}`),
            ...(subtitle && { subtitle }),
            ...(step.attempts > 1 && {
              attempts: t('runs.attempts.default', { number: step.attempts }),
            }),
            ...(step.errorCode && {
              detail: (
                <Text variant="label" tone="danger">
                  {errorMessage(t, step.errorCode)}
                </Text>
              ),
            }),
          };
        })}
      />
      {errorCode && !isExplained && <FormMessage>{errorMessage(t, errorCode)}</FormMessage>}
    </div>
  );
}

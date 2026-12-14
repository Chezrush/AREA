import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { RetryAlert } from '@/components/RetryAlert';
import styles from '@/features/runs/RunSteps.module.css';
import { useRun } from '@/features/runs/useRuns';
import { useComponentName } from '@/features/services/useComponentName';
import { errorMessage } from '@/i18n/errorMessage';

interface RunStepsProps {
  runId: string;
  services: Schema<'Service'>[];
}

/** Steps that a run went through, with the result of each one and the reason of a failure. */
export function RunSteps({ runId, services }: RunStepsProps) {
  const { t } = useTranslation();
  const run = useRun(runId);
  const nameOf = useComponentName(services);

  if (run.isPending) {
    return (
      <p role="status" className={styles.message}>
        {t('session.loading.default')}
      </p>
    );
  }
  if (!run.data) {
    return (
      <div className={styles.message}>
        <RetryAlert isRetrying={run.isFetching} onRetry={run.refetch}>
          {errorMessage(t, run.error.message)}
        </RetryAlert>
      </div>
    );
  }

  const { steps = [], errorCode } = run.data;
  const describe = ({ kind, serviceId, componentId, branch }: Schema<'RunStep'>) => {
    if (kind !== 'condition') {
      return nameOf(kind === 'trigger' ? 'actions' : 'reactions', serviceId, componentId);
    }
    return branch && t(branch === 'true' ? 'builder.branch.yes' : 'builder.branch.no');
  };
  // A run can fail outside the steps that the server lists.
  const isExplained = steps.some((step) => step.errorCode);

  return (
    <>
      <ol className={styles.steps}>
        {steps.map((step) => (
          <li key={step.nodeId} className={styles.step}>
            <div className={styles.text}>
              <strong>{t(`runs.step.${step.kind}`)}</strong>
              <span>{describe(step)}</span>
              {step.errorCode && (
                <span className={styles.error}>{errorMessage(t, step.errorCode)}</span>
              )}
              {step.attempts > 1 && (
                <span>{t('runs.attempts.default', { number: step.attempts })}</span>
              )}
            </div>
            <span>
              {step.status === 'failed' && <span aria-hidden="true">⚠ </span>}
              {t(`runs.status.${step.status}`)}
            </span>
          </li>
        ))}
      </ol>
      {errorCode && !isExplained && <p className={styles.message}>{errorMessage(t, errorCode)}</p>}
    </>
  );
}

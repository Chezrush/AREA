import type { Schema } from '@area/api-client';
import type { Ref } from 'react';
import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { Alert } from '@/components/Alert';
import { Switch } from '@/components/Switch';
import { useComponentName } from '@/features/services/useComponentName';
import { useToggleWorkflow } from '@/features/workflows/useWorkflows';
import styles from '@/features/workflows/WorkflowItem.module.css';
import { errorMessage } from '@/i18n/errorMessage';

interface WorkflowItemProps {
  workflow: Schema<'Workflow'>;
  services: Schema<'Service'>[];
  nameRef?: Ref<HTMLHeadingElement> | undefined;
}

/** A workflow of the list: its name, what starts it, and the switch that enables it. */
export function WorkflowItem({ workflow, services, nameRef }: WorkflowItemProps) {
  const { t } = useTranslation();
  const toggle = useToggleWorkflow(workflow.id);
  const nameOf = useComponentName(services);
  const { id, name, enabled, graph } = workflow;
  const trigger = graph.nodes.find(({ kind }) => kind === 'trigger');

  return (
    <article className={styles.workflow}>
      <div className={styles.row}>
        <div className={styles.text}>
          <h2 ref={nameRef} tabIndex={-1} className={styles.name}>
            {name}
          </h2>
          <p className={styles.trigger}>
            {nameOf('actions', trigger?.serviceId, trigger?.componentId)}
          </p>
        </div>
        <div className={styles.controls}>
          <Link
            to={`/workflows/${id}/runs`}
            className={styles.history}
            aria-label={t('workflows.history.label', { name })}
          >
            {t('runs.title.default')}
          </Link>
          <Switch
            label={t('workflows.toggle.label', { name })}
            isSelected={enabled}
            isPending={toggle.isPending}
            onChange={toggle.mutate}
          >
            {t(enabled ? 'workflows.state.enabled' : 'workflows.state.disabled')}
          </Switch>
        </div>
      </div>
      {toggle.isError && (
        <Alert>
          {t('workflows.toggleFailed.default', {
            name,
            reason: errorMessage(t, toggle.error.code),
          })}
        </Alert>
      )}
    </article>
  );
}

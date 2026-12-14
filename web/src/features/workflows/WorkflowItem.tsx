import type { Schema } from '@area/api-client';
import type { Ref } from 'react';
import { useTranslation } from 'react-i18next';
import { Alert } from '@/components/Alert';
import { Switch } from '@/components/Switch';
import { useToggleWorkflow } from '@/features/workflows/useWorkflows';
import styles from '@/features/workflows/WorkflowItem.module.css';
import { errorMessage } from '@/i18n/errorMessage';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface WorkflowItemProps {
  workflow: Schema<'Workflow'>;
  services: Schema<'Service'>[];
  nameRef?: Ref<HTMLHeadingElement> | undefined;
}

/** A workflow of the list: its name, what starts it, and the switch that enables it. */
export function WorkflowItem({ workflow, services, nameRef }: WorkflowItemProps) {
  const { t } = useTranslation();
  const toggle = useToggleWorkflow(workflow.id);
  const trigger = useTriggerText(workflow, services);
  const { name, enabled } = workflow;

  return (
    <article className={styles.workflow}>
      <div className={styles.row}>
        <div className={styles.text}>
          <h2 ref={nameRef} tabIndex={-1} className={styles.name}>
            {name}
          </h2>
          <p className={styles.trigger}>{trigger}</p>
        </div>
        <Switch
          label={t('workflows.toggle.label', { name })}
          isSelected={enabled}
          isPending={toggle.isPending}
          onChange={toggle.mutate}
        >
          {t(enabled ? 'workflows.state.enabled' : 'workflows.state.disabled')}
        </Switch>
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

/** Service and action that start a workflow. Their ids stand for them outside the catalogue. */
function useTriggerText({ graph }: Schema<'Workflow'>, services: Schema<'Service'>[]): string {
  const localized = useLocalizedText();
  const { serviceId = '', componentId = '' } =
    graph.nodes.find(({ kind }) => kind === 'trigger') ?? {};
  const service = services.find(({ id }) => id === serviceId);
  const action = service?.actions.find(({ id }) => id === componentId);
  return [
    service ? localized(service.name) : serviceId,
    action ? localized(action.description) : componentId,
  ].join(' · ');
}

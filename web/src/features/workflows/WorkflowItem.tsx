import type { Schema } from '@area/api-client';
import { AreaCard, Button, FlowChain, FormMessage, StatusBadge, Switch, type Tone } from '@area/ui';
import { CircleCheck, CirclePause } from 'lucide-react';
import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { serviceMark } from '@/features/services/ServiceMark';
import { useComponentName } from '@/features/services/useComponentName';
import { useToggleWorkflow } from '@/features/workflows/useWorkflows';
import { errorMessage } from '@/i18n/errorMessage';
import { useLocalizedText } from '@/i18n/useLocalizedText';

interface WorkflowItemProps {
  workflow: Schema<'Workflow'>;
  services: Schema<'Service'>[];
  /** Colour of the block. It carries no information. */
  tone: Tone;
  /** Moves focus to this workflow, such as the first one of a new page of the list. */
  hasFocus: boolean;
}

/** A workflow of the list: its name, what starts it, its services and the switch that enables it. */
export function WorkflowItem({ workflow, services, tone, hasFocus }: WorkflowItemProps) {
  const { t } = useTranslation();
  const toggle = useToggleWorkflow(workflow.id);
  const nameOf = useComponentName(services);
  const localized = useLocalizedText();
  const { id, name, enabled, graph } = workflow;
  const linkId = `workflow-${id}`;
  const trigger = graph.nodes.find(({ kind }) => kind === 'trigger');
  const steps = graph.nodes
    .filter(({ kind }) => kind === 'trigger' || kind === 'reaction')
    .map(({ id: nodeId, serviceId = '' }) => {
      const service = services.find((known) => known.id === serviceId);
      const serviceName = service ? localized(service.name) : serviceId;
      return { id: nodeId, name: serviceName, ...serviceMark(serviceId, serviceName) };
    });

  useEffect(() => {
    if (hasFocus) document.getElementById(linkId)?.focus();
  }, [hasFocus, linkId]);

  return (
    <AreaCard
      level={2}
      tone={tone}
      linkId={linkId}
      name={name}
      href={`/workflows/${id}/runs`}
      description={nameOf('actions', trigger?.serviceId, trigger?.componentId)}
      isPaused={!enabled}
      chain={
        <FlowChain
          steps={steps}
          summary={steps.map((step) => step.name).join(', ')}
          isOff={!enabled}
        />
      }
      status={
        <StatusBadge
          kind={enabled ? 'ok' : 'neutral'}
          icon={enabled ? CircleCheck : CirclePause}
          label={t(enabled ? 'workflows.state.enabled' : 'workflows.state.disabled')}
        />
      }
      actions={
        <>
          <Button
            variant="quiet"
            size="sm"
            label={t('runs.title.default')}
            aria-label={t('workflows.history.label', { name })}
            href={`/workflows/${id}/runs`}
          />
          <Switch
            label={t('workflows.toggle.label', { name })}
            isSelected={enabled}
            // Not disabled while the server answers: the switch would lose focus.
            isReadOnly={toggle.isPending}
            onChange={(isOn) => toggle.mutate(isOn)}
          />
        </>
      }
      {...(toggle.isError && {
        callToAction: (
          <FormMessage>
            {t('workflows.toggleFailed.default', {
              name,
              reason: errorMessage(t, toggle.error.code),
            })}
          </FormMessage>
        ),
      })}
    />
  );
}

import type { Schema } from '@area/api-client';
import { ComponentSelect } from '@/features/builder/ComponentSelect';
import type { ComponentRef, Step } from '@/features/builder/draft';
import { ParamFields } from '@/features/builder/ParamFields';

interface StepFormProps {
  kind: 'actions' | 'reactions';
  services: Schema<'Service'>[];
  step: Step;
  label: string;
  placeholder: string;
  onChoose: (component: ComponentRef) => void;
  onParam: (name: string, value: string | boolean) => void;
}

/** What a step does, then the parameters that its component declares. */
export function StepForm({ kind, services, step, onChoose, onParam, ...select }: StepFormProps) {
  const component = services
    .find(({ id }) => id === step.component?.serviceId)
    ?.[kind].find(({ id }) => id === step.component?.componentId);

  return (
    <>
      <ComponentSelect
        {...select}
        kind={kind}
        services={services}
        value={step.component}
        onChange={onChoose}
      />
      {component && (
        <ParamFields schema={component.params} values={step.params} onChange={onParam} />
      )}
    </>
  );
}

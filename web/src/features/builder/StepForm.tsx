import type { Schema } from '@area/api-client';
import { useTranslation } from 'react-i18next';
import { ComponentSelect } from '@/features/builder/ComponentSelect';
import { componentOf } from '@/features/builder/catalogue';
import type { ComponentRef, Draft, Step } from '@/features/builder/draft';
import { outputGroups } from '@/features/builder/outputGroups';
import { ParamFields } from '@/features/builder/ParamFields';
import type { ErrorOf } from '@/features/builder/saveErrors';

interface StepFormProps {
  kind: 'actions' | 'reactions';
  services: Schema<'Service'>[];
  draft: Draft;
  step: Step;
  label: string;
  placeholder: string;
  errorOf: ErrorOf;
  onChoose: (component: ComponentRef) => void;
  onParam: (name: string, value: string | boolean) => void;
}

/** What a step does, then the parameters that its component declares. */
export function StepForm({
  kind,
  services,
  draft,
  step,
  errorOf,
  onChoose,
  onParam,
  ...select
}: StepFormProps) {
  const { t } = useTranslation();
  const component = componentOf(services, step);

  return (
    <>
      <ComponentSelect
        {...select}
        kind={kind}
        services={services}
        error={errorOf(`${step.id}/componentId`)}
        value={step.component}
        onChange={onChoose}
      />
      {component && (
        <ParamFields
          schema={component.params}
          values={step.params}
          references={outputGroups(t, services, draft, step.id)}
          errorOf={(name) => errorOf(`${step.id}/params/${name}`)}
          onChange={onParam}
        />
      )}
    </>
  );
}

import type { Schema } from '@area/api-client';
import type { Step } from '@/features/builder/draft';

/** Data that a step publishes: the key of the catalogue, and the reference that stands for it. */
export interface Output {
  key: string;
  reference: string;
}

/** Component that a step uses, as the catalogue describes it. */
export function componentOf(services: Schema<'Service'>[], step: Step) {
  const kind = step.id === 'trigger' ? 'actions' : 'reactions';
  return services
    .find(({ id }) => id === step.component?.serviceId)
    ?.[kind].find(({ id }) => id === step.component?.componentId);
}

/** Data that a step publishes once it has run, as its component declares it in the catalogue. */
export function outputsOf(services: Schema<'Service'>[], step: Step): Output[] {
  const node = step.id === 'trigger' ? 'trigger' : `node_${step.id}`;
  return Object.keys(componentOf(services, step)?.outputs ?? {}).map((key) => ({
    key,
    reference: `{{ ${node}.${key} }}`,
  }));
}

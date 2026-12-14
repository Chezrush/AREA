import type { Schema } from '@area/api-client';
import { componentOf } from '@/features/builder/catalogue';
import type { Condition, Draft, Step } from '@/features/builder/draft';

type Edge = Schema<'Edge'>;

/** Graph of the API contract for a draft. What is empty is left out: the server says what is missing. */
export function toGraph(draft: Draft, services: Schema<'Service'>[]): Schema<'Graph'> {
  const { trigger, reactions, condition } = draft;
  const stepNode = (step: Step) => toStepNode(step, services);

  if (!condition) {
    return {
      nodes: [trigger, ...reactions].map(stepNode),
      edges: chain(trigger.id, reactions, 'next'),
    };
  }
  return {
    nodes: [
      ...[trigger, ...reactions].map(stepNode),
      toConditionNode(condition),
      ...[...condition.yes, ...condition.no].map(stepNode),
    ],
    edges: [
      ...chain(trigger.id, [...reactions, condition], 'next'),
      ...chain(condition.id, condition.yes, 'true'),
      ...chain(condition.id, condition.no, 'false'),
    ],
  };
}

/** Edges that run through steps one after the other. No step gives no edge. */
function chain(from: string, steps: { id: string }[], firstBranch: Edge['branch']): Edge[] {
  return steps.map(({ id }, index) => ({
    from: steps[index - 1]?.id ?? from,
    to: id,
    branch: index === 0 ? firstBranch : 'next',
  }));
}

function toStepNode(step: Step, services: Schema<'Service'>[]): Schema<'Node'> {
  const schema = componentOf(services, step)?.params;
  const params: Record<string, string | number | boolean> = {};
  for (const [name, { type }] of Object.entries(schema?.properties ?? {})) {
    const value = step.params[name];
    // A box that was never ticked is a "no" when the server needs an answer.
    if (type === 'boolean' && schema?.required?.includes(name)) params[name] = value === true;
    else if (value !== undefined && value !== '') params[name] = toParam(value, type);
  }
  return {
    id: step.id,
    kind: step.id === 'trigger' ? 'trigger' : 'reaction',
    ...step.component,
    params,
  };
}

/** A number that cannot be read is sent as it was typed, so that the server refuses its field. */
function toParam(value: string | boolean, type: Schema<'ParamSchema'>['type']) {
  if (typeof value === 'boolean' || type === 'string') return value;
  const number = Number(value);
  return value.trim() !== '' && Number.isFinite(number) ? number : value;
}

function toConditionNode({ id, value, operator, compareTo }: Condition): Schema<'Node'> {
  const hasComparison = operator !== 'exists' && compareTo !== '';
  return {
    id,
    kind: 'condition',
    condition: { value, operator, ...(hasComparison && { compareTo }) },
  };
}

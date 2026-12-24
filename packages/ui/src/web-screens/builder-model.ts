import type { RichPart } from '../components/RichField';
import {
  type Connection,
  catalog,
  type Locale,
  type Operation,
  type ServiceId,
  serviceById,
  type Texts,
} from './builder-data';

export interface Step {
  id: string;
  /** Null until a service, then an operation, are chosen. */
  service: ServiceId | null;
  op: string | null;
  values: Record<string, string | readonly RichPart[]>;
  account: string;
}

export type Operator = 'eq' | 'ne' | 'contains' | 'empty';

export interface Condition {
  /** `trigger output`, such as "t.prerelease". */
  ref: string;
  op: Operator;
  value: string;
}

export interface Graph {
  name: string;
  trigger: Step | null;
  condition: Condition | null;
  yes: readonly Step[];
  no: readonly Step[];
}

export type Branch = 'yes' | 'no';

export interface Problem {
  /** Written on the step. */
  message: string;
  /** Written under each field. */
  fields: Record<string, string>;
}

export const blank = (id: string): Step => ({
  id,
  service: null,
  op: null,
  values: {},
  account: '',
});

export const operationOf = (step: Step, locale: Locale): Operation | undefined =>
  catalog(locale).find((operation) => operation.id === step.op);

/** A step set up with an operation and its initial values. */
export function configured(id: string, op: string, locale: Locale): Step {
  const operation = catalog(locale).find((candidate) => candidate.id === op);
  if (!operation) return blank(id);
  return {
    id,
    service: operation.service,
    op,
    account: serviceById(operation.service).accounts[0] ?? '',
    values: Object.fromEntries(
      operation.fields.map((field) => [
        field.id,
        field.initial ?? (field.kind === 'rich' ? [] : ''),
      ]),
    ),
  };
}

export const allSteps = (graph: Graph): Step[] => [
  ...(graph.trigger ? [graph.trigger] : []),
  ...graph.yes,
  ...graph.no,
];

export const branchOf = (graph: Graph, id: string): Branch | null =>
  graph.yes.some((step) => step.id === id)
    ? 'yes'
    : graph.no.some((step) => step.id === id)
      ? 'no'
      : null;

/** The steps whose values a step can use: those that always run before it. */
export function before(graph: Graph, id: string): Step[] {
  if (!graph.trigger || id === graph.trigger.id) return [];
  const branch = branchOf(graph, id);
  if (!branch) return [graph.trigger];
  const chain = graph[branch];
  return [
    graph.trigger,
    ...chain.slice(
      0,
      chain.findIndex((step) => step.id === id),
    ),
  ];
}

/** How a value is called, from the whole graph: a value of a later step keeps its name. */
export function valueLabel(graph: Graph, ref: string, locale: Locale): string {
  const [stepId = '', output] = ref.split('.');
  const step = allSteps(graph).find((candidate) => candidate.id === stepId);
  return (
    (step && operationOf(step, locale)?.outputs.find((value) => value.id === output)?.label) ?? ref
  );
}

export function isAvailable(graph: Graph, stepId: string, ref: string, locale: Locale): boolean {
  const [source, output] = ref.split('.');
  return before(graph, stepId).some(
    (step) =>
      step.id === source &&
      operationOf(step, locale)?.outputs.some((value) => value.id === output) === true,
  );
}

const email = /^[^\s@]+@[^\s@]+\.[^\s@]+(\s*,\s*[^\s@]+@[^\s@]+\.[^\s@]+)*$/;

/** What keeps a step from being saved, or null. */
export function problemOf(graph: Graph, step: Step, locale: Locale, t: Texts): Problem | null {
  const operation = operationOf(step, locale);
  if (!operation) {
    return {
      message: step === graph.trigger ? t.chooseTriggerOp : t.chooseOp,
      fields: {},
    };
  }
  const fields: Record<string, string> = {};
  let message = '';
  for (const field of operation.fields) {
    const value = step.values[field.id] ?? '';
    let error = '';
    if (typeof value === 'string') {
      if (field.need && value.trim() === '') error = field.need;
      else if (field.isEmail && value !== '' && !email.test(value.trim())) error = t.badEmail;
    } else {
      const late = value.find(
        (part): part is { ref: string } =>
          typeof part !== 'string' && !isAvailable(graph, step.id, part.ref, locale),
      );
      const empty = value.every((part) => typeof part === 'string' && part.trim() === '');
      if (field.need && empty) error = field.need;
      if (late) error = t.lateValue(valueLabel(graph, late.ref, locale));
    }
    if (error === '') continue;
    fields[field.id] = error;
    message ||= error === field.need && field.short ? field.short : error;
  }
  return message === '' ? null : { message, fields };
}

export function conditionProblem(graph: Graph, locale: Locale, t: Texts): Problem | null {
  const { condition, trigger } = graph;
  if (!condition) return null;
  const output =
    trigger &&
    operationOf(trigger, locale)?.outputs.find((value) => `t.${value.id}` === condition.ref);
  if (!output) return { message: t.needValue, fields: { ref: t.needValue } };
  if (condition.op !== 'empty' && condition.value.trim() === '') {
    return { message: t.needExpected, fields: { value: t.needExpected } };
  }
  return null;
}

/** The problems of a graph by step id, the condition under "condition". */
export function problems(graph: Graph, locale: Locale, t: Texts): Record<string, Problem> {
  const found: [string, Problem | null][] = [
    ...allSteps(graph).map((step): [string, Problem | null] => [
      step.id,
      problemOf(graph, step, locale, t),
    ]),
    ['condition', conditionProblem(graph, locale, t)],
  ];
  return Object.fromEntries(found.filter((entry): entry is [string, Problem] => entry[1] !== null));
}

export const isComplete = (graph: Graph): boolean =>
  graph.trigger !== null && graph.yes.length + graph.no.length > 0;

/** Services of the steps that are not connected. */
export const missingServices = (
  graph: Graph,
  connections: Partial<Record<ServiceId, Connection>>,
): ServiceId[] => [
  ...new Set(
    allSteps(graph).flatMap((step) =>
      step.service && connections[step.service] === 'off' ? [step.service] : [],
    ),
  ),
];

/** Swaps a reaction with its neighbour in its branch. */
export function move(graph: Graph, id: string, delta: -1 | 1): Graph {
  const branch = branchOf(graph, id);
  if (!branch) return graph;
  const chain = [...graph[branch]];
  const at = chain.findIndex((step) => step.id === id);
  const to = at + delta;
  const moved = chain[at];
  const other = chain[to];
  if (!moved || !other) return graph;
  chain[at] = other;
  chain[to] = moved;
  return { ...graph, [branch]: chain };
}

export function insert(graph: Graph, branch: Branch, index: number, step: Step): Graph {
  const chain = [...graph[branch]];
  chain.splice(index, 0, step);
  return { ...graph, [branch]: chain };
}

export const update = (graph: Graph, id: string, change: (step: Step) => Step): Graph => ({
  ...graph,
  trigger: graph.trigger?.id === id ? change(graph.trigger) : graph.trigger,
  yes: graph.yes.map((step) => (step.id === id ? change(step) : step)),
  no: graph.no.map((step) => (step.id === id ? change(step) : step)),
});

export const remove = (graph: Graph, id: string): Graph => ({
  ...graph,
  yes: graph.yes.filter((step) => step.id !== id),
  no: graph.no.filter((step) => step.id !== id),
});

export interface Change {
  kind: 'changed' | 'added' | 'removed' | 'renamed' | 'reordered';
  /** The step, when the change is about one. */
  step?: Step | 'condition';
}

/** What differs from the last save. */
export function changes(saved: Graph, graph: Graph): Change[] {
  const found: Change[] = [];
  if (saved.name !== graph.name) found.push({ kind: 'renamed' });
  const old = new Map(allSteps(saved).map((step) => [step.id, step]));
  for (const step of allSteps(graph)) {
    const previous = old.get(step.id);
    if (!previous) found.push({ kind: 'added', step });
    else if (JSON.stringify(previous) !== JSON.stringify(step)) {
      found.push({ kind: 'changed', step });
    }
    old.delete(step.id);
  }
  for (const step of old.values()) found.push({ kind: 'removed', step });
  if (JSON.stringify(saved.condition) !== JSON.stringify(graph.condition)) {
    found.push({ kind: 'changed', step: 'condition' });
  }
  if (found.length === 0 && JSON.stringify(saved) !== JSON.stringify(graph)) {
    found.push({ kind: 'reordered' });
  }
  return found;
}

/** Whether the condition holds for a sample value. */
export function holds(condition: Condition, sample: string): boolean {
  const value = condition.value.trim().toLowerCase();
  const tested = sample.trim().toLowerCase();
  switch (condition.op) {
    case 'eq':
      return tested === value;
    case 'ne':
      return tested !== value;
    case 'contains':
      return tested.includes(value);
    case 'empty':
      return tested === '';
  }
}

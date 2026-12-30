import type { Schema } from '@area/api-client';
import type { FlowStep } from '@area/ui-native';
import type { TFunction } from 'i18next';

import { serviceMark } from '@/features/services/serviceMark';

type Graph = Schema<'Graph'>;
type Node = Schema<'Node'>;

/** One node of a workflow, as the screens show it. */
export interface WorkflowStep {
  id: string;
  serviceId?: string;
  /** What it does, else its identifier when the catalogue does not know it. */
  title: string;
  /** The name of the service; none for a condition. */
  service?: string;
  /** The letters or the logo of its drop. */
  mark: Omit<FlowStep, 'id'>;
  /** What happens around a condition, in words. */
  note?: string;
}

/** The nodes in the order they run: the trigger, then each branch from its start to its end. */
function inOrder(graph: Graph) {
  const found = new Map<string, { node: Node; isOtherwise: boolean }>();
  const visit = (id: string | undefined, isOtherwise: boolean) => {
    const node = graph.nodes.find((candidate) => candidate.id === id);
    if (!node || found.has(node.id)) return;
    found.set(node.id, { node, isOtherwise });
    for (const branch of ['next', 'true', 'false'] as const) {
      const edge = graph.edges.find((next) => next.from === node.id && next.branch === branch);
      visit(edge?.to, isOtherwise || branch === 'false');
    }
  };
  visit(graph.nodes.find(({ kind }) => kind === 'trigger')?.id, false);
  // A node no edge leads to is still shown.
  for (const { id } of graph.nodes) visit(id, false);
  return [...found.values()];
}

/** The steps of a workflow, named from the catalogue in the given language. */
export function workflowSteps(
  graph: Graph,
  services: readonly Schema<'Service'>[],
  language: 'en' | 'fr',
  t: TFunction,
): WorkflowStep[] {
  return inOrder(graph).map(({ node, isOtherwise }) => {
    if (node.kind === 'condition') {
      const hasOtherwise = graph.edges.some(
        ({ from, branch }) => from === node.id && branch === 'false',
      );
      return {
        id: node.id,
        title: t('steps.condition.default'),
        mark: { mark: t('steps.condition.mark') },
        ...(!hasOtherwise && { note: t('steps.condition.stops') }),
      };
    }
    const service = services.find(({ id }) => id === node.serviceId);
    const component = [...(service?.actions ?? []), ...(service?.reactions ?? [])].find(
      ({ id }) => id === node.componentId,
    );
    const name = service?.name[language] ?? node.serviceId ?? node.id;
    return {
      id: node.id,
      ...(node.serviceId && { serviceId: node.serviceId }),
      title: component?.description[language] ?? node.id,
      service: name,
      mark: serviceMark(node.serviceId ?? '', name),
      ...(isOtherwise && { note: t('steps.otherwise.default') }),
    };
  });
}

/** The drops of a workflow, and the same in words. */
export function chainOf(steps: readonly WorkflowStep[]): { steps: FlowStep[]; summary: string } {
  return {
    steps: steps.map(({ id, mark }) => ({ id, ...mark })),
    summary: steps.map(({ service, title }) => service ?? title).join(', '),
  };
}

import type { Schema } from '@area/api-client';

/** An action or a reaction of the catalogue. */
export interface ComponentRef {
  serviceId: string;
  componentId: string;
}

/** What the user typed for the parameters of a step, by name. A number is kept as it was typed. */
export type Params = Record<string, string | boolean>;

/** A trigger or a reaction being written. Its component is null until the user picks one. */
export interface Step {
  id: string;
  component: ComponentRef | null;
  params: Params;
}

/** A list of reactions: before the condition, or in one of its two branches. */
export type ListName = 'main' | 'yes' | 'no';

/** Test that sends the workflow into one of two branches, which never join again. */
export interface Condition {
  id: string;
  /** Reference to the value to test, such as `{{ trigger.title }}`. Empty until the user picks one. */
  value: string;
  operator: Schema<'Condition'>['operator'];
  compareTo: string;
  yes: Step[];
  no: Step[];
}

/**
 * Workflow being written: one trigger, then reactions in the order they will run, then at most one
 * condition. There is a single place for a condition, so a second one cannot be written.
 */
export interface Draft {
  name: string;
  trigger: Step;
  reactions: Step[];
  condition: Condition | null;
  /** Ids are never reused: a reference to a removed step must not reach another one. */
  nextId: number;
}

/** A new workflow: nothing is chosen yet, and one reaction is waiting. */
export const EMPTY_DRAFT: Draft = {
  name: '',
  trigger: emptyStep('trigger'),
  reactions: [emptyStep('1')],
  condition: null,
  nextId: 2,
};

/** Reactions of a list, in the order they will run. */
export function reactionsOf(draft: Draft, list: ListName): Step[] {
  if (list === 'main') return draft.reactions;
  return draft.condition?.[list] ?? [];
}

/** Picks what a step does. The values typed for another component are forgotten. */
export function chooseComponent(draft: Draft, id: string, component: ComponentRef): Draft {
  return updateStep(draft, id, (step) =>
    step.component?.serviceId === component.serviceId &&
    step.component.componentId === component.componentId
      ? step
      : { ...step, component, params: {} },
  );
}

/** Sets the value of a parameter of a step. */
export function setParam(draft: Draft, id: string, name: string, value: string | boolean): Draft {
  return updateStep(draft, id, (step) => ({ ...step, params: { ...step.params, [name]: value } }));
}

/** Adds an empty reaction to a list, at an index. */
export function insertReaction(draft: Draft, list: ListName, index: number): Draft {
  const added = emptyStep(String(draft.nextId));
  return {
    ...withReactions(draft, list, insertAt(reactionsOf(draft, list), index, added)),
    nextId: draft.nextId + 1,
  };
}

/** Moves a reaction inside its list. Its id does not change, so references to it stay right. */
export function moveReaction(draft: Draft, list: ListName, from: number, to: number): Draft {
  const reactions = reactionsOf(draft, list);
  const moved = reactions[from];
  if (!moved) return draft;
  const others = reactions.filter((reaction) => reaction !== moved);
  return withReactions(draft, list, insertAt(others, to, moved));
}

/** Removes a reaction from its list. */
export function removeReaction(draft: Draft, list: ListName, index: number): Draft {
  return withReactions(
    draft,
    list,
    reactionsOf(draft, list).filter((_reaction, position) => position !== index),
  );
}

/** Ends the workflow with a condition, unless it already has one. */
export function addCondition(draft: Draft): Draft {
  if (draft.condition) return draft;
  const id = String(draft.nextId);
  return {
    ...draft,
    condition: { id, value: '', operator: 'equals', compareTo: '', yes: [], no: [] },
    nextId: draft.nextId + 1,
  };
}

/** Changes what the condition tests. */
export function updateCondition(
  draft: Draft,
  test: Partial<Pick<Condition, 'value' | 'operator' | 'compareTo'>>,
): Draft {
  return draft.condition ? { ...draft, condition: { ...draft.condition, ...test } } : draft;
}

/** Removes the condition. The reactions of its branches are kept, at the end of the workflow. */
export function removeCondition(draft: Draft): Draft {
  const reactions = (['main', 'yes', 'no'] as const).flatMap((list) => reactionsOf(draft, list));
  return { ...draft, reactions, condition: null };
}

/** Steps that always run before a step, or before the condition: those whose data it can use. */
export function stepsBefore(draft: Draft, id: string): Step[] {
  const main = [draft.trigger, ...draft.reactions];
  const paths = [
    main,
    [...main, ...reactionsOf(draft, 'yes')],
    [...main, ...reactionsOf(draft, 'no')],
  ];
  const path = paths.find((steps) => steps.some((step) => step.id === id));
  return path
    ? path.slice(
        0,
        path.findIndex((step) => step.id === id),
      )
    : main;
}

function withReactions(draft: Draft, list: ListName, reactions: Step[]): Draft {
  if (list === 'main') return { ...draft, reactions };
  return draft.condition
    ? { ...draft, condition: { ...draft.condition, [list]: reactions } }
    : draft;
}

function insertAt(reactions: Step[], index: number, added: Step): Step[] {
  return [...reactions.slice(0, index), added, ...reactions.slice(index)];
}

function emptyStep(id: string): Step {
  return { id, component: null, params: {} };
}

function updateStep(draft: Draft, id: string, update: (step: Step) => Step): Draft {
  const updateIfFound = (step: Step) => (step.id === id ? update(step) : step);
  return {
    ...draft,
    trigger: updateIfFound(draft.trigger),
    reactions: draft.reactions.map(updateIfFound),
    condition: draft.condition && {
      ...draft.condition,
      yes: draft.condition.yes.map(updateIfFound),
      no: draft.condition.no.map(updateIfFound),
    },
  };
}

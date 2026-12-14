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

/** Workflow being written: one trigger, then reactions in the order they will run. */
export interface Draft {
  trigger: Step;
  reactions: Step[];
  /** Ids are never reused: a reference to a removed step must not reach another one. */
  nextId: number;
}

/** A new workflow: nothing is chosen yet, and one reaction is waiting. */
export const EMPTY_DRAFT: Draft = {
  trigger: emptyStep('trigger'),
  reactions: [emptyStep('1')],
  nextId: 2,
};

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

/** Adds an empty reaction at an index: 0 puts it right after the trigger. */
export function insertReaction(draft: Draft, index: number): Draft {
  return {
    ...draft,
    reactions: insertAt(draft.reactions, index, emptyStep(String(draft.nextId))),
    nextId: draft.nextId + 1,
  };
}

/** Moves a reaction to an index. Its id does not change, so references to it stay right. */
export function moveReaction(draft: Draft, id: string, index: number): Draft {
  const moved = draft.reactions.find((reaction) => reaction.id === id);
  if (!moved) return draft;
  const others = draft.reactions.filter((reaction) => reaction !== moved);
  return { ...draft, reactions: insertAt(others, index, moved) };
}

/** Removes a reaction. */
export function removeReaction(draft: Draft, id: string): Draft {
  return { ...draft, reactions: draft.reactions.filter((reaction) => reaction.id !== id) };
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
  };
}

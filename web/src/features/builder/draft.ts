/** An action or a reaction of the catalogue. */
export interface ComponentRef {
  serviceId: string;
  componentId: string;
}

/** A reaction of the workflow being written. Its component is null until the user picks one. */
export interface Reaction {
  id: string;
  component: ComponentRef | null;
}

/** Workflow being written: one trigger, then reactions in the order they will run. */
export interface Draft {
  trigger: ComponentRef | null;
  reactions: Reaction[];
  /** Ids are never reused: a reference to a removed step must not reach another one. */
  nextId: number;
}

/** A new workflow: nothing is chosen yet, and one reaction is waiting. */
export const EMPTY_DRAFT: Draft = {
  trigger: null,
  reactions: [{ id: '1', component: null }],
  nextId: 2,
};

/** Picks the action that starts the workflow. */
export function chooseTrigger(draft: Draft, trigger: ComponentRef): Draft {
  return { ...draft, trigger };
}

/** Picks what a reaction does. */
export function chooseReaction(draft: Draft, id: string, component: ComponentRef): Draft {
  const reactions = draft.reactions.map((reaction) =>
    reaction.id === id ? { ...reaction, component } : reaction,
  );
  return { ...draft, reactions };
}

/** Adds an empty reaction at an index: 0 puts it right after the trigger. */
export function insertReaction(draft: Draft, index: number): Draft {
  const added: Reaction = { id: String(draft.nextId), component: null };
  return {
    ...draft,
    reactions: insertAt(draft.reactions, index, added),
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

function insertAt(reactions: Reaction[], index: number, added: Reaction): Reaction[] {
  return [...reactions.slice(0, index), added, ...reactions.slice(index)];
}

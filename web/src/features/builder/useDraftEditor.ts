import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  addCondition,
  type Draft,
  insertReaction,
  type ListName,
  moveReaction,
  reactionsOf,
  removeCondition,
  removeReaction,
} from '@/features/builder/draft';
import { reactionName } from '@/features/builder/stepName';

/**
 * Changes that add, move or remove steps. Each one gives the message to announce to screen readers,
 * and puts focus back on the step concerned.
 */
export function useDraftEditor(draft: Draft, onChange: (draft: Draft) => void) {
  const { t } = useTranslation();
  const [change, setChange] = useState({ count: 0, message: '' });
  const nextFocus = useRef<string[]>([]);

  // A step that moves or goes away loses focus: the first target that exists gets it back.
  useEffect(() => {
    if (change.count === 0) return;
    const targets = nextFocus.current.map((id) => document.getElementById(id));
    targets.find((target) => target !== null)?.focus();
  }, [change.count]);

  function apply(next: Draft, message: string, ...focus: string[]) {
    nextFocus.current = focus;
    setChange(({ count }) => ({ count: count + 1, message }));
    onChange(next);
  }

  return {
    change,

    add(list: ListName, index: number) {
      const message = t('builder.announce.added', { step: reactionName(t, list, index) });
      apply(insertReaction(draft, list, index), message, `step-${draft.nextId}`);
    },

    move(list: ListName, from: number, to: number) {
      const id = reactionsOf(draft, list)[from]?.id;
      const buttons = to < from ? [`up-${id}`, `down-${id}`] : [`down-${id}`, `up-${id}`];
      const message = t('builder.announce.moved', { step: reactionName(t, list, to) });
      apply(moveReaction(draft, list, from, to), message, ...buttons);
    },

    remove(list: ListName, index: number) {
      const reactions = reactionsOf(draft, list);
      const neighbour = reactions[index + 1] ?? reactions[index - 1];
      const parent = list === 'main' ? 'trigger' : draft.condition?.id;
      const message = t('builder.announce.removed', { step: reactionName(t, list, index) });
      apply(removeReaction(draft, list, index), message, `step-${neighbour?.id ?? parent}`);
    },

    addCondition() {
      apply(addCondition(draft), t('builder.announce.conditionAdded'), `step-${draft.nextId}`);
    },

    removeCondition() {
      const last = draft.reactions.at(-1) ?? draft.trigger;
      apply(removeCondition(draft), t('builder.announce.conditionRemoved'), `step-${last.id}`);
    },
  };
}

/** What {@link useDraftEditor} gives. */
export type DraftEditor = ReturnType<typeof useDraftEditor>;

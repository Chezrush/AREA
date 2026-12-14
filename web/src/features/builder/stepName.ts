import type { TFunction } from 'i18next';
import { type Draft, type ListName, reactionsOf } from '@/features/builder/draft';

/** Name of the reaction at an index of a list, such as `Reaction 2` or `If yes: reaction 1`. */
export function reactionName(t: TFunction, list: ListName, index: number): string {
  return t(`builder.reaction.${list}`, { position: index + 1 });
}

/** Name of the trigger or of a reaction, as its card shows it. */
export function stepName(t: TFunction, draft: Draft, id: string): string {
  for (const list of ['main', 'yes', 'no'] as const) {
    const index = reactionsOf(draft, list).findIndex((step) => step.id === id);
    if (index >= 0) return reactionName(t, list, index);
  }
  return t('builder.trigger.default');
}

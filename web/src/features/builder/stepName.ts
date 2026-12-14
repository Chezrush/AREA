import type { TFunction } from 'i18next';
import type { ListName } from '@/features/builder/draft';

/** Name of the reaction at an index of a list, such as `Reaction 2` or `If yes: reaction 1`. */
export function reactionName(t: TFunction, list: ListName, index: number): string {
  return t(`builder.reaction.${list}`, { position: index + 1 });
}

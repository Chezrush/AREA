import { describe, expect, it } from 'vitest';
import {
  chooseReaction,
  chooseTrigger,
  EMPTY_DRAFT,
  insertReaction,
  moveReaction,
  removeReaction,
} from './draft';

const ids = (draft: typeof EMPTY_DRAFT) => draft.reactions.map(({ id }) => id);
const three = insertReaction(insertReaction(EMPTY_DRAFT, 1), 2);

describe('draft', () => {
  it('picks the trigger and what a reaction does', () => {
    const issue = { serviceId: 'github', componentId: 'new_issue' };
    const message = { serviceId: 'discord', componentId: 'send_message' };
    const draft = chooseReaction(chooseTrigger(three, issue), '2', message);

    expect(draft.trigger).toEqual(issue);
    expect(draft.reactions.map(({ component }) => component)).toEqual([null, message, null]);
  });

  it('inserts a reaction anywhere, with no maximum', () => {
    expect(ids(insertReaction(three, 0))).toEqual(['4', '1', '2', '3']);
    expect(ids(insertReaction(three, 1))).toEqual(['1', '4', '2', '3']);
    const five = insertReaction(insertReaction(three, 3), 4);
    expect(ids(five)).toEqual(['1', '2', '3', '4', '5']);
  });

  it('moves a reaction without changing any id', () => {
    expect(ids(moveReaction(three, '3', 0))).toEqual(['3', '1', '2']);
    expect(ids(moveReaction(three, '1', 1))).toEqual(['2', '1', '3']);
  });

  it('never gives the id of a removed reaction to another one', () => {
    const removed = removeReaction(three, '3');

    expect(ids(removed)).toEqual(['1', '2']);
    expect(ids(insertReaction(removed, 2))).toEqual(['1', '2', '4']);
  });

  it('never changes the draft it receives', () => {
    expect(ids(three)).toEqual(['1', '2', '3']);
    expect(ids(EMPTY_DRAFT)).toEqual(['1']);
  });
});

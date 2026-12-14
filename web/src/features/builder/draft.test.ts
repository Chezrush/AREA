import { describe, expect, it } from 'vitest';
import {
  chooseComponent,
  EMPTY_DRAFT,
  insertReaction,
  moveReaction,
  removeReaction,
  setParam,
} from './draft';

const ids = (draft: typeof EMPTY_DRAFT) => draft.reactions.map(({ id }) => id);
const three = insertReaction(insertReaction(EMPTY_DRAFT, 1), 2);

const issue = { serviceId: 'github', componentId: 'new_issue' };
const message = { serviceId: 'discord', componentId: 'send_message' };

describe('draft', () => {
  it('picks what the trigger and a reaction do', () => {
    const draft = chooseComponent(chooseComponent(three, 'trigger', issue), '2', message);

    expect(draft.trigger.component).toEqual(issue);
    expect(draft.reactions.map(({ component }) => component)).toEqual([null, message, null]);
  });

  it('forgets the values of a step only when it does something else', () => {
    const typed = setParam(chooseComponent(three, '1', message), '1', 'message', 'Hello');

    expect(typed.reactions[0]?.params).toEqual({ message: 'Hello' });
    expect(chooseComponent(typed, '1', message).reactions[0]?.params).toEqual({ message: 'Hello' });
    expect(chooseComponent(typed, '1', issue).reactions[0]?.params).toEqual({});
  });

  it('moves a reaction with its values', () => {
    const moved = moveReaction(setParam(three, '3', 'message', 'Hello'), '3', 0);

    expect(moved.reactions[0]).toMatchObject({ id: '3', params: { message: 'Hello' } });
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

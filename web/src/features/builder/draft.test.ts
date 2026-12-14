import { describe, expect, it } from 'vitest';
import {
  addCondition,
  chooseComponent,
  EMPTY_DRAFT,
  insertReaction,
  type ListName,
  moveReaction,
  reactionsOf,
  removeCondition,
  removeReaction,
  setParam,
  stepsBefore,
} from './draft';

const ids = (draft: typeof EMPTY_DRAFT) => draft.reactions.map(({ id }) => id);
const three = insertReaction(insertReaction(EMPTY_DRAFT, 'main', 1), 'main', 2);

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
    const moved = moveReaction(setParam(three, '3', 'message', 'Hello'), 'main', 2, 0);

    expect(moved.reactions[0]).toMatchObject({ id: '3', params: { message: 'Hello' } });
  });

  it('inserts a reaction anywhere, with no maximum', () => {
    expect(ids(insertReaction(three, 'main', 0))).toEqual(['4', '1', '2', '3']);
    expect(ids(insertReaction(three, 'main', 1))).toEqual(['1', '4', '2', '3']);
    const five = insertReaction(insertReaction(three, 'main', 3), 'main', 4);
    expect(ids(five)).toEqual(['1', '2', '3', '4', '5']);
  });

  it('moves a reaction without changing any id', () => {
    expect(ids(moveReaction(three, 'main', 2, 0))).toEqual(['3', '1', '2']);
    expect(ids(moveReaction(three, 'main', 0, 1))).toEqual(['2', '1', '3']);
  });

  it('never gives the id of a removed reaction to another one', () => {
    const removed = removeReaction(three, 'main', 2);

    expect(ids(removed)).toEqual(['1', '2']);
    expect(ids(insertReaction(removed, 'main', 2))).toEqual(['1', '2', '4']);
  });

  it('never changes the draft it receives', () => {
    expect(ids(three)).toEqual(['1', '2', '3']);
    expect(ids(EMPTY_DRAFT)).toEqual(['1']);
  });
});

describe('condition of a draft', () => {
  // Reactions 1 to 3, condition 4, then 5 and 6 if yes, 7 if no.
  const start = addCondition(three);
  const yes = insertReaction(insertReaction(start, 'yes', 0), 'yes', 1);
  const full = insertReaction(yes, 'no', 0);
  const idsOf = (draft: typeof full, list: ListName) =>
    reactionsOf(draft, list).map(({ id }) => id);

  it('is the only one', () => {
    expect(addCondition(full)).toBe(full);
  });

  it('has two branches that change on their own', () => {
    const changed = removeReaction(moveReaction(full, 'yes', 1, 0), 'no', 0);

    expect(idsOf(full, 'yes')).toEqual(['5', '6']);
    expect(idsOf(changed, 'yes')).toEqual(['6', '5']);
    expect(idsOf(changed, 'no')).toEqual([]);
    expect(idsOf(changed, 'main')).toEqual(['1', '2', '3']);
  });

  it('keeps the reactions of its branches, with their values, when it goes away', () => {
    const removed = removeCondition(setParam(full, '7', 'message', 'Hello'));

    expect(removed.condition).toBeNull();
    expect(idsOf(removed, 'main')).toEqual(['1', '2', '3', '5', '6', '7']);
    expect(removed.reactions.at(-1)?.params).toEqual({ message: 'Hello' });
  });

  it('gives a step only the steps that always run before it', () => {
    const idsBefore = (id: string) => stepsBefore(full, id).map((step) => step.id);

    expect(idsBefore('trigger')).toEqual([]);
    expect(idsBefore('2')).toEqual(['trigger', '1']);
    expect(idsBefore('4')).toEqual(['trigger', '1', '2', '3']);
    expect(idsBefore('6')).toEqual(['trigger', '1', '2', '3', '5']);
    expect(idsBefore('7')).toEqual(['trigger', '1', '2', '3']);
  });
});

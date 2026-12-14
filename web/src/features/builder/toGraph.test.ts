import type { Schema } from '@area/api-client';
import { describe, expect, it } from 'vitest';
import {
  addCondition,
  chooseComponent,
  EMPTY_DRAFT,
  insertReaction,
  removeReaction,
  setParam,
  updateCondition,
} from '@/features/builder/draft';
import { toGraph } from './toGraph';

const name = { en: '', fr: '' };
const component = (
  id: string,
  properties: Schema<'ParamsSchema'>['properties'],
  required: string[] = [],
) => ({
  id,
  description: name,
  params: { type: 'object' as const, required, properties },
  outputs: {},
});
const text = { type: 'string' as const };
const services: Schema<'Service'>[] = [
  {
    id: 'github',
    name,
    auth: { type: 'oauth2' },
    actions: [component('new_issue', { repository: text })],
    reactions: [component('comment_issue', { repository: text, issue_number: text, body: text })],
  },
  {
    id: 'discord',
    name,
    auth: { type: 'oauth2' },
    actions: [],
    reactions: [component('send_message', { message: text, mention_here: { type: 'boolean' } })],
  },
];

const issue = { serviceId: 'github', componentId: 'new_issue' };
const comment = { serviceId: 'github', componentId: 'comment_issue' };
const message = { serviceId: 'discord', componentId: 'send_message' };

describe('toGraph', () => {
  it('gives the workflow of the demo: a condition and its two branches', () => {
    let draft = chooseComponent(removeReaction(EMPTY_DRAFT, 'main', 0), 'trigger', issue);
    draft = setParam(draft, 'trigger', 'repository', 'octocat/hello-world');
    draft = updateCondition(addCondition(draft), {
      value: '{{ trigger.title }}',
      operator: 'contains',
      compareTo: 'bug',
    });
    draft = insertReaction(insertReaction(draft, 'yes', 0), 'yes', 1);
    draft = chooseComponent(insertReaction(draft, 'no', 0), '3', message);
    draft = setParam(setParam(draft, '3', 'message', 'Bug'), '3', 'mention_here', true);
    draft = setParam(chooseComponent(draft, '4', comment), '4', 'issue_number', '12');
    draft = setParam(chooseComponent(draft, '5', message), '5', 'message', 'New issue');

    expect(toGraph(draft, services)).toEqual({
      nodes: [
        {
          id: 'trigger',
          kind: 'trigger',
          ...issue,
          params: { repository: 'octocat/hello-world' },
        },
        {
          id: '2',
          kind: 'condition',
          condition: { value: '{{ trigger.title }}', operator: 'contains', compareTo: 'bug' },
        },
        { id: '3', kind: 'reaction', ...message, params: { message: 'Bug', mention_here: true } },
        { id: '4', kind: 'reaction', ...comment, params: { issue_number: '12' } },
        { id: '5', kind: 'reaction', ...message, params: { message: 'New issue' } },
      ],
      edges: [
        { from: 'trigger', to: '2', branch: 'next' },
        { from: '2', to: '3', branch: 'true' },
        { from: '3', to: '4', branch: 'next' },
        { from: '2', to: '5', branch: 'false' },
      ],
    });
  });

  it('gives no edge to an empty branch, and no value to compare to with "exists"', () => {
    const draft = updateCondition(addCondition(EMPTY_DRAFT), {
      value: '{{ trigger.title }}',
      operator: 'exists',
      compareTo: 'bug',
    });
    const graph = toGraph(draft, services);

    expect(graph.edges).toEqual([
      { from: 'trigger', to: '1', branch: 'next' },
      { from: '1', to: '2', branch: 'next' },
    ]);
    expect(graph.nodes[2]?.condition).toEqual({ value: '{{ trigger.title }}', operator: 'exists' });
  });

  it('sends each value with its declared type, and leaves out the empty ones', () => {
    const lamp = { serviceId: 'lamp', componentId: 'light' };
    const typed: Record<string, string> = { level: '12', ratio: '0.5', wrong: 'abc', empty: '' };
    let draft = chooseComponent(EMPTY_DRAFT, '1', lamp);
    for (const [param, value] of Object.entries(typed)) {
      draft = setParam(draft, '1', param, value);
    }
    const properties: Schema<'ParamsSchema'>['properties'] = {
      level: { type: 'integer' },
      ratio: { type: 'number' },
      wrong: { type: 'integer' },
      empty: text,
      sure: { type: 'boolean' },
      maybe: { type: 'boolean' },
    };
    const light = component('light', properties, ['sure']);
    const service = { id: 'lamp', name, auth: { type: 'none' as const }, actions: [] };

    expect(toGraph(draft, [{ ...service, reactions: [light] }]).nodes[1]?.params).toEqual({
      level: 12,
      ratio: 0.5,
      wrong: 'abc',
      sure: false,
    });
  });
});

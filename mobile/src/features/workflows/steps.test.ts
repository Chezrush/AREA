import { beforeEach, describe, expect, it } from '@jest/globals';

import { i18n } from '@/i18n';

import { chainOf, workflowSteps } from './steps';
import { catalogue } from './testing';

const node = (id: string, serviceId: string, componentId: string) => ({
  id,
  kind: 'reaction' as const,
  serviceId,
  componentId,
});
const trigger = { ...node('trigger', 'github', 'new_issue'), kind: 'trigger' as const };
const condition = { id: 'node_1', kind: 'condition' as const };
const steps = (graph: Parameters<typeof workflowSteps>[0]) =>
  workflowSteps(graph, catalogue.services, 'en', i18n.t);

describe('workflowSteps', () => {
  beforeEach(async () => {
    await i18n.changeLanguage('en');
  });

  it('follows the edges, whatever the order of the nodes, and names them from the catalogue', () => {
    const found = steps({
      nodes: [node('node_2', 'discord', 'send_message'), trigger],
      edges: [{ from: 'trigger', to: 'node_2', branch: 'next' }],
    });
    expect(found.map(({ title, service }) => [title, service])).toEqual([
      ['New issue', 'GitHub'],
      ['Send a message', 'Discord'],
    ]);
    expect(chainOf(found)).toEqual({
      steps: [
        { id: 'trigger', mark: 'Gi', provider: 'github' },
        { id: 'node_2', mark: 'Di', provider: 'discord' },
      ],
      summary: 'GitHub, Discord',
    });
  });

  it('says that the workflow stops when a condition has no other branch', () => {
    const found = steps({
      nodes: [trigger, condition, node('node_2', 'discord', 'send_message')],
      edges: [
        { from: 'trigger', to: 'node_1', branch: 'next' },
        { from: 'node_1', to: 'node_2', branch: 'true' },
      ],
    });
    expect(found[1]).toMatchObject({ title: 'Condition', note: expect.stringMatching(/stops/) });
    expect(found[2]?.note).toBeUndefined();
  });

  it('shows the other branch last and says when it runs', () => {
    const found = steps({
      nodes: [
        trigger,
        condition,
        node('node_3', 'discord', 'send_message'),
        node('node_2', 'discord', 'send_message'),
      ],
      edges: [
        { from: 'trigger', to: 'node_1', branch: 'next' },
        { from: 'node_1', to: 'node_3', branch: 'false' },
        { from: 'node_1', to: 'node_2', branch: 'true' },
      ],
    });
    expect(found.map(({ id }) => id)).toEqual(['trigger', 'node_1', 'node_2', 'node_3']);
    expect(found[1]?.note).toBeUndefined();
    expect(found[3]?.note).toMatch(/not met/);
  });

  it('keeps a node the catalogue does not know, by its identifiers', () => {
    const [found] = steps({ nodes: [{ ...trigger, serviceId: 'gone' }], edges: [] });
    expect(found).toMatchObject({ title: 'trigger', service: 'gone', mark: { mark: 'go' } });
  });
});

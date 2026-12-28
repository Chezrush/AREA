import type { Schema } from '@area/api-client';
import { describe, expect, it } from 'vitest';
import type { Draft, Step } from '@/features/builder/draft';
import { outputGroups } from '@/features/builder/outputGroups';
import { i18n } from '@/i18n/i18n';

const text = { en: 'x', fr: 'x' };
const params = { type: 'object' as const, properties: {} };
const services: Schema<'Service'>[] = [
  {
    id: 'weather',
    name: text,
    auth: { type: 'none' },
    actions: [{ id: 'rain', description: text, params, outputs: { city: 'string' } }],
    reactions: [
      { id: 'report', description: text, params, outputs: { report_id: 'string' } },
      { id: 'silent', description: text, params, outputs: {} },
    ],
  },
];
const step = (id: string, componentId: string): Step => ({
  id,
  component: { serviceId: 'weather', componentId },
  params: {},
});
const draft: Draft = {
  name: '',
  trigger: step('trigger', 'rain'),
  reactions: [step('1', 'silent'), step('5', 'report')],
  condition: {
    id: '2',
    value: '',
    operator: 'equals',
    compareTo: '',
    yes: [step('3', 'report'), step('4', 'silent')],
    no: [step('6', 'report'), step('7', 'silent')],
  },
  nextId: 8,
};
const offered = (id: string) =>
  outputGroups(i18n.t, services, draft, id).map(
    ({ label, options }) => `${label}: ${options.map((option) => option.id).join()}`,
  );

describe('outputGroups', () => {
  it('offers nothing to the trigger, which runs first', () => {
    expect(offered('trigger')).toEqual([]);
  });

  it('offers the data of the earlier steps only, and skips those that publish none', () => {
    expect(offered('5')).toEqual(['Trigger: {{ trigger.city }}']);
    expect(offered('2')).toEqual([
      'Trigger: {{ trigger.city }}',
      'Reaction 2: {{ node_5.report_id }}',
    ]);
  });

  it('does not offer a branch the data of the other one', () => {
    expect(offered('4')).toEqual([
      'Trigger: {{ trigger.city }}',
      'Reaction 2: {{ node_5.report_id }}',
      'If yes: reaction 1: {{ node_3.report_id }}',
    ]);
    expect(offered('7')).toEqual([
      'Trigger: {{ trigger.city }}',
      'Reaction 2: {{ node_5.report_id }}',
      'If no: reaction 1: {{ node_6.report_id }}',
    ]);
  });
});

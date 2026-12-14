import type { Schema } from '@area/api-client';
import type { Draft } from '@/features/builder/draft';

/** Gives the translated error of a field of the builder: `name`, or `<step id>/<place>`. */
export type ErrorOf = (field: string) => string | undefined;

interface SaveErrors {
  /** Error code of each field. */
  fields: Record<string, string>;
  /** Codes of the errors that belong to no field. */
  others: string[];
}

/** Finds the field of the builder behind each error of a refused graph. */
export function locateErrors(
  errors: Schema<'FieldError'>[],
  { nodes }: Schema<'Graph'>,
): SaveErrors {
  const located: SaveErrors = { fields: {}, others: [] };
  for (const { field, code } of errors) {
    const [, index, place] = /^\/graph\/nodes\/(\d+)\/(.+)$/.exec(field) ?? [];
    const node = nodes[Number(index)];
    if (field === '/name') {
      located.fields.name ??= code;
    } else if (!node || !place) {
      located.others.push(code);
    } else {
      // A single list picks the service and the component.
      const key = `${node.id}/${place === 'serviceId' ? 'componentId' : place}`;
      const param = place.startsWith('params/') ? place.slice('params/'.length) : undefined;
      // The server has one code for a value that is missing and for one that is wrong.
      const isMissing = param !== undefined && node.params?.[param] === undefined;
      located.fields[key] ??= isMissing ? 'validation.required' : code;
    }
  }
  return located;
}

/** Value of a field of the builder: an error goes away once the value it is about has changed. */
export function fieldValue(draft: Draft, field: string): unknown {
  if (field === 'name') return draft.name;
  const [id, place, name = ''] = field.split('/');
  const { trigger, reactions, condition } = draft;
  if (condition && condition.id === id)
    return condition[name as 'value' | 'operator' | 'compareTo'];
  const steps = [trigger, ...reactions, ...(condition?.yes ?? []), ...(condition?.no ?? [])];
  const step = steps.find((candidate) => candidate.id === id);
  return place === 'params' ? step?.params[name] : step?.component;
}

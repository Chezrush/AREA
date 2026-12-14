import type { Schema } from '@area/api-client';
import type { TFunction } from 'i18next';
import type { SelectGroup } from '@/components/Select';
import { outputsOf } from '@/features/builder/catalogue';
import { type Draft, stepsBefore } from '@/features/builder/draft';
import { stepName } from '@/features/builder/stepName';

/** Data that a step can use, under the name of the earlier step that publishes it. */
export function outputGroups(
  t: TFunction,
  services: Schema<'Service'>[],
  draft: Draft,
  id: string,
): SelectGroup[] {
  return stepsBefore(draft, id)
    .map((step) => ({
      id: step.id,
      name: stepName(t, draft, step.id),
      options: outputsOf(services, step).map(({ key, reference }) => ({
        id: reference,
        name: key,
      })),
    }))
    .filter(({ options }) => options.length > 0);
}

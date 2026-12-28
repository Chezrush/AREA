import type { Schema } from '@area/api-client';
import type { OptionGroup } from '@area/ui';
import type { TFunction } from 'i18next';
import { outputsOf } from '@/features/builder/catalogue';
import { type Draft, stepsBefore } from '@/features/builder/draft';
import { stepName } from '@/features/builder/stepName';

/** Data that a step can use, under the name of the earlier step that publishes it. */
export function outputGroups(
  t: TFunction,
  services: Schema<'Service'>[],
  draft: Draft,
  id: string,
): OptionGroup[] {
  return stepsBefore(draft, id)
    .map((step) => ({
      id: step.id,
      label: stepName(t, draft, step.id),
      options: outputsOf(services, step).map(({ key, reference }) => ({
        id: reference,
        label: key,
      })),
    }))
    .filter(({ options }) => options.length > 0);
}

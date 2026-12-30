import type { Schema } from '@area/api-client';
import type { TFunction } from 'i18next';

type Run = Schema<'Run'>;

/** When a run started, or was asked for when it still waits. */
export const startOf = (run: Run) => new Date(run.startedAt ?? run.createdAt);

/** The runs of each day, in the order received, under a name such as "Today". */
export function byDay(runs: readonly Run[], language: 'en' | 'fr', t: TFunction, now = new Date()) {
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  const names = new Map([
    [now.toDateString(), t('runs.day.today')],
    [yesterday.toDateString(), t('runs.day.yesterday')],
  ]);
  const format = new Intl.DateTimeFormat(language, { dateStyle: 'full' });
  const days = new Map<string, { day: string; runs: Run[] }>();
  for (const run of runs) {
    const date = startOf(run);
    const key = date.toDateString();
    const group = days.get(key) ?? { day: names.get(key) ?? format.format(date), runs: [] };
    group.runs.push(run);
    days.set(key, group);
  }
  return [...days.values()];
}

import { useQuery } from '@tanstack/react-query';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

/** Lengths of the periods that can be chosen, in days, today included. */
export const PERIODS = [1, 7, 30] as const;

/** Length of a period, in days. */
export type Period = (typeof PERIODS)[number];

const DAY_MS = 86_400_000;

/** First and last day of the period that ends today, as the UTC days the server counts. */
function bounds(days: Period) {
  const now = Date.now();
  const day = (time: number) => new Date(time).toISOString().slice(0, 10);
  return { from: day(now - (days - 1) * DAY_MS), to: day(now) };
}

/** Gives the activity of the user over the last days. */
export function useStats(days: Period) {
  const query = bounds(days);

  return useQuery({
    queryKey: ['stats', query.from, query.to],
    queryFn: ({ signal }) => bodyOrThrow(api.GET('/v1/stats', { params: { query }, signal })),
  });
}

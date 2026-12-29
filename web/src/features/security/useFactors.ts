import { useQuery } from '@tanstack/react-query';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

/** Key of the second factors in the query cache. */
export const FACTORS_KEY = ['factors'];

/** Gives the second factors of the account. No secret comes with them. */
export function useFactors() {
  return useQuery({
    queryKey: FACTORS_KEY,
    queryFn: ({ signal }) => bodyOrThrow(api.GET('/v1/auth/factors', { signal })),
  });
}

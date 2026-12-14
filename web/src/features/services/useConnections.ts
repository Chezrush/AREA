import { useQuery } from '@tanstack/react-query';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

/** Gives the services the user has connected: at most one connection per service. */
export function useConnections() {
  return useQuery({
    queryKey: ['connections'],
    queryFn: async ({ signal }) => {
      const params = { query: { limit: 100 } };
      const page = await bodyOrThrow(api.GET('/v1/connections', { params, signal }));
      return page.items;
    },
  });
}

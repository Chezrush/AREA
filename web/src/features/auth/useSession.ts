import { useQuery } from '@tanstack/react-query';
import { api } from '@/app/api';

/** Gives the logged-in user, `null` for a visitor, or an error when the server cannot answer. */
export function useSession() {
  return useQuery({
    queryKey: ['session'],
    queryFn: async ({ signal }) => {
      const { data, response } = await api.GET('/v1/auth/me', { signal });
      if (data) return data;
      if (response.status === 401) return null;
      throw new Error(`GET /v1/auth/me answered ${response.status}`);
    },
  });
}

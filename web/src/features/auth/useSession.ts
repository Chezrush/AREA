import type { Schema } from '@area/api-client';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/app/api';

const SESSION_KEY = ['session'];

/** Gives the logged-in user, `null` for a visitor, or an error when the server cannot answer. */
export function useSession() {
  // Typed as a User: what login gives has no second step, unlike the answer of /v1/auth/me.
  return useQuery<Schema<'User'> | null>({
    queryKey: SESSION_KEY,
    queryFn: async ({ signal }) => {
      const { data, response } = await api.GET('/v1/auth/me', { signal });
      if (data) return data;
      if (response.status === 401) return null;
      throw new Error(`GET /v1/auth/me answered ${response.status}`);
    },
  });
}

/** Changes who is logged in, and forgets everything loaded for the previous user. */
export function useReplaceSession() {
  const queryClient = useQueryClient();
  return async (user: Schema<'User'> | null) => {
    await queryClient.cancelQueries();
    queryClient.setQueryData(SESSION_KEY, user);
    // Not clear(): the components that show the session would no longer be updated.
    queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== SESSION_KEY[0] });
  };
}

import { useQuery } from '@tanstack/react-query';

import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';
import { ApiError } from '@/features/workflows/workflowsApi';

/** The accounts the user connected to services, to know which ones must be connected again. */
export function useConnections() {
  const { api } = useSession();
  const { address } = useServerAddress();

  return useQuery({
    queryKey: ['connections', address],
    enabled: api !== null,
    queryFn: async () => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.GET('/v1/connections');
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data.items;
    },
  });
}

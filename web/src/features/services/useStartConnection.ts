import { useMutation } from '@tanstack/react-query';
import { ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import { leaveTo } from '@/app/leaveTo';

/** Sends the browser to a service, where the user gives access to their account. */
export function useStartConnection() {
  return useMutation({
    mutationFn: async (serviceId: string) => {
      const { authorizationUrl } = await bodyOrThrow(
        api.POST('/v1/connections', { body: { serviceId } }),
      );
      // Also refuses javascript: addresses, which would run in this page.
      if (!authorizationUrl.startsWith('https://')) throw new ApiError('provider.unavailable');
      leaveTo(authorizationUrl);
    },
  });
}

import { useQuery } from '@tanstack/react-query';
import { ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

const SUPPORTED_SCHEMA_VERSION = 1;

/** Gives the services, actions and reactions that the server declares in `/about.json`. */
export function useCatalog() {
  return useQuery({
    queryKey: ['catalog'],
    queryFn: async ({ signal }) => {
      const about = await bodyOrThrow(api.GET('/about.json', { signal }));
      if (about.schema_version !== SUPPORTED_SCHEMA_VERSION) {
        throw new ApiError('catalogue.unsupported_version');
      }
      return about.services;
    },
  });
}

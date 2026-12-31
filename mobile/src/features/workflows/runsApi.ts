import type { Schema } from '@area/api-client';
import { useQuery } from '@tanstack/react-query';
import { ApiError } from '@/api/ApiError';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

import { workflowKey } from './workflowsApi';

/** The workflow, for its name and the graph that names its nodes. */
export function useWorkflow(id: string) {
  const { api } = useSession();
  const { address } = useServerAddress();

  return useQuery({
    queryKey: workflowKey(address, id),
    enabled: api !== null,
    queryFn: async () => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.GET('/v1/workflows/{workflowId}', {
        params: { path: { workflowId: id } },
      });
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data;
    },
  });
}

/** The latest runs of a workflow, newest first. */
export function useRuns(workflowId: string) {
  const { api } = useSession();
  const { address } = useServerAddress();

  return useQuery({
    queryKey: ['runs', address, workflowId],
    enabled: api !== null,
    queryFn: async () => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.GET('/v1/workflows/{workflowId}/runs', {
        params: { path: { workflowId } },
      });
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data.items;
    },
  });
}

/** The service catalogue, which gives the readable name of a node's action or reaction. */
export function useCatalogue() {
  const { api } = useSession();
  const { address } = useServerAddress();

  return useQuery({
    queryKey: ['catalogue', address],
    enabled: api !== null,
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: async () => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.GET('/about.json');
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data;
    },
  });
}

/**
 * Readable name of a node, in the given language: the description of its action or reaction in
 * the catalogue, else the node id, so a failure is always located even when a name is missing.
 */
export function nodeName(
  nodeId: string,
  graph: Schema<'Graph'> | undefined,
  catalogue: Schema<'About'> | undefined,
  language: 'en' | 'fr',
): string {
  const node = graph?.nodes.find((candidate) => candidate.id === nodeId);
  const service = catalogue?.services.find((candidate) => candidate.id === node?.serviceId);
  const component = [...(service?.actions ?? []), ...(service?.reactions ?? [])].find(
    (candidate) => candidate.id === node?.componentId,
  );
  return component ? `${component.description[language]} (${nodeId})` : nodeId;
}

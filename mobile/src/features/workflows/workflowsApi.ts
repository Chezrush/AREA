import type { Schema } from '@area/api-client';
import {
  type InfiniteData,
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from '@tanstack/react-query';

import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

import { toneAt } from './tones';

type Workflow = Schema<'Workflow'>;
type WorkflowPage = Schema<'WorkflowPage'>;

/** A failed API call, carrying the error code of the contract to translate. */
export class ApiError extends Error {
  constructor(readonly code: string) {
    super(code);
  }
}

/** Code of a failed call: the problem's `code`, or `server.unavailable` when nothing answered. */
export function errorCode(error: unknown): string {
  return error instanceof ApiError ? error.code : 'server.unavailable';
}

/**
 * Retries a failed query at most twice, and only when nothing answered or the server was
 * unavailable: an answer such as `404` or `501` would only come back the same.
 */
export function retryApiCall(failureCount: number, error: unknown): boolean {
  return failureCount < 2 && errorCode(error) === 'server.unavailable';
}

/** Cache key of the workflow list; it changes with the server, so lists never mix. */
export function workflowsKey(address: string | null) {
  return ['workflows', address] as const;
}

/** Cache key of one workflow. */
export function workflowKey(address: string | null, id: string) {
  return ['workflow', address, id] as const;
}

/** The user's workflows, newest first, one page of 20 at a time. */
export function useWorkflows() {
  const { api } = useSession();
  const { address } = useServerAddress();

  return useInfiniteQuery({
    queryKey: workflowsKey(address),
    enabled: api !== null,
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page: WorkflowPage) => page.nextCursor,
    queryFn: async ({ pageParam }) => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.GET('/v1/workflows', {
        params: { query: pageParam ? { cursor: pageParam } : {} },
      });
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data;
    },
  });
}

/** Replaces one workflow in every loaded page. */
function replaceWorkflow(
  pages: InfiniteData<WorkflowPage> | undefined,
  id: string,
  change: (workflow: Workflow) => Workflow,
) {
  if (!pages) return pages;
  return {
    ...pages,
    pages: pages.pages.map((page) => ({
      ...page,
      items: page.items.map((workflow) => (workflow.id === id ? change(workflow) : workflow)),
    })),
  };
}

/**
 * Enables or disables a workflow, in the list and on its own screen. The switch moves at once and moves back if the server refuses,
 * so the list always ends up showing the server state.
 */
export function useSetWorkflowEnabled() {
  const { api } = useSession();
  const { address } = useServerAddress();
  const queryClient = useQueryClient();
  const key = workflowsKey(address);

  return useMutation({
    mutationFn: async ({ id, enabled }: { id: string; enabled: boolean }) => {
      if (!api) throw new ApiError('unknown.default');
      const { data, error } = await api.PATCH('/v1/workflows/{workflowId}', {
        params: { path: { workflowId: id } },
        body: { enabled },
      });
      if (!data) throw new ApiError(error?.code ?? 'unknown.default');
      return data;
    },
    onMutate: async ({ id, enabled }) => {
      const own = workflowKey(address, id);
      await Promise.all([
        queryClient.cancelQueries({ queryKey: key }),
        queryClient.cancelQueries({ queryKey: own }),
      ]);
      const previous = queryClient.getQueryData<InfiniteData<WorkflowPage>>(key);
      const previousOwn = queryClient.getQueryData<Workflow>(own);
      queryClient.setQueryData<Workflow>(own, (workflow) => workflow && { ...workflow, enabled });
      queryClient.setQueryData<InfiniteData<WorkflowPage>>(key, (pages) =>
        replaceWorkflow(pages, id, (workflow) => ({ ...workflow, enabled })),
      );
      return { previous, previousOwn };
    },
    onError: (_error, { id }, context) => {
      queryClient.setQueryData(key, context?.previous);
      queryClient.setQueryData(workflowKey(address, id), context?.previousOwn);
    },
    onSuccess: (saved) => {
      queryClient.setQueryData<Workflow>(
        workflowKey(address, saved.id),
        (workflow) => workflow && saved,
      );
      queryClient.setQueryData<InfiniteData<WorkflowPage>>(key, (pages) =>
        replaceWorkflow(pages, saved.id, () => saved),
      );
    },
  });
}

/** The colour a workflow has in the list; the first one when it was not opened from there. */
export function useWorkflowTone(id: string) {
  const { address } = useServerAddress();
  const list = useQueryClient().getQueryData<InfiniteData<WorkflowPage>>(workflowsKey(address));
  const items = list?.pages.flatMap((page) => page.items) ?? [];
  return toneAt(
    Math.max(
      0,
      items.findIndex((workflow) => workflow.id === id),
    ),
  );
}

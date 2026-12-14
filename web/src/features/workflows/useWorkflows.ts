import type { Schema } from '@area/api-client';
import {
  type InfiniteData,
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from '@tanstack/react-query';
import { type ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

type Pages = InfiniteData<Schema<'WorkflowPage'>>;

const WORKFLOWS_KEY = ['workflows'];

/** Gives the workflows of the user, newest first, one page after the other. */
export function useWorkflows() {
  return useInfiniteQuery({
    queryKey: WORKFLOWS_KEY,
    initialPageParam: '',
    getNextPageParam: (page: Schema<'WorkflowPage'>) => page.nextCursor,
    queryFn: ({ pageParam, signal }) => {
      const params = { query: pageParam ? { cursor: pageParam } : {} };
      return bodyOrThrow(api.GET('/v1/workflows', { params, signal }));
    },
  });
}

/**
 * Enables or disables a workflow. The list changes once the server has answered: after a failure
 * the same press sends the same request again, as the API asks.
 */
export function useToggleWorkflow(workflowId: string) {
  const queryClient = useQueryClient();

  return useMutation<Schema<'Workflow'>, ApiError, boolean>({
    mutationFn: (enabled) =>
      bodyOrThrow(
        api.PATCH('/v1/workflows/{workflowId}', {
          params: { path: { workflowId } },
          body: { enabled },
        }),
      ),
    onSuccess: async (changed) => {
      // A list on its way may hold the state from before the change.
      await queryClient.cancelQueries({ queryKey: WORKFLOWS_KEY });
      queryClient.setQueryData<Pages>(WORKFLOWS_KEY, (list) => list && replaceIn(list, changed));
    },
  });
}

function replaceIn(list: Pages, changed: Schema<'Workflow'>): Pages {
  const pages = list.pages.map((page) => ({
    ...page,
    items: page.items.map((workflow) => (workflow.id === changed.id ? changed : workflow)),
  }));
  return { ...list, pages };
}

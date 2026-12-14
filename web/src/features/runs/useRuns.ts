import type { Schema } from '@area/api-client';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';

/** Time between two looks at what may have changed. The browser pauses them in a hidden tab. */
const LIST_REFRESH = 10_000;
const RUN_REFRESH = 3_000;

/** Gives a workflow, for its name. */
export function useWorkflow(workflowId: string) {
  return useQuery({
    queryKey: ['workflow', workflowId],
    queryFn: ({ signal }) =>
      bodyOrThrow(
        api.GET('/v1/workflows/{workflowId}', { params: { path: { workflowId } }, signal }),
      ),
  });
}

/** Gives the runs of a workflow, newest first, one page after the other, and keeps them fresh. */
export function useRuns(workflowId: string) {
  return useInfiniteQuery({
    queryKey: ['runs', workflowId],
    refetchInterval: LIST_REFRESH,
    initialPageParam: '',
    getNextPageParam: (page: Schema<'RunPage'>) => page.nextCursor,
    queryFn: ({ pageParam, signal }) => {
      const query = pageParam ? { cursor: pageParam } : {};
      const params = { path: { workflowId }, query };
      return bodyOrThrow(api.GET('/v1/workflows/{workflowId}/runs', { params, signal }));
    },
  });
}

/** Gives a run with its steps, and keeps it fresh until it ends. */
export function useRun(runId: string) {
  return useQuery<Schema<'Run'>>({
    queryKey: ['run', runId],
    refetchInterval: ({ state }) => (state.data?.finishedAt ? false : RUN_REFRESH),
    queryFn: ({ signal }) =>
      bodyOrThrow(api.GET('/v1/runs/{runId}', { params: { path: { runId } }, signal })),
  });
}

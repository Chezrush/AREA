import type { Schema } from '@area/api-client';
import { useMutation } from '@tanstack/react-query';
import { useRef } from 'react';
import { type ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import type { Draft } from '@/features/builder/draft';
import { toGraph } from '@/features/builder/toGraph';

/**
 * Creates a workflow from a draft. Sending the same draft again after a failure keeps its
 * `Idempotency-Key`, so that a lost answer does not create a second workflow.
 */
export function useSaveWorkflow(services: Schema<'Service'>[]) {
  const last = useRef({ content: '', key: '' });

  return useMutation<Schema<'Workflow'>, ApiError, Draft>({
    mutationFn: (draft) => {
      const body = { name: draft.name.trim(), graph: toGraph(draft, services) };
      const content = JSON.stringify(body);
      if (content !== last.current.content) last.current = { content, key: newKey() };
      const header = { 'Idempotency-Key': last.current.key };
      return bodyOrThrow(api.POST('/v1/workflows', { body, params: { header } }));
    },
    onSuccess: () => {
      last.current = { content: '', key: '' };
    },
  });
}

/** `crypto.randomUUID` is missing when the page is not served over HTTPS nor from this machine. */
function newKey(): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('');
}

import type { Schema } from '@area/api-client';

/** Refusal of the API: its error code, and the code of each invalid field. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    readonly fields: Schema<'FieldError'>[] = [],
    /** Seconds to wait, from the `Retry-After` header of a refusal by a limit. */
    readonly retryAfter: number | undefined = undefined,
  ) {
    super(code);
  }
}

interface Answer<Data> {
  data?: Data;
  error?: unknown;
  response: Response;
}

/** Gives the body of a successful call, and throws an {@link ApiError} for any other outcome. */
export async function bodyOrThrow<Data>(call: Promise<Answer<Data>>): Promise<Data> {
  const answer = await call.catch(() => null);
  if (answer?.response.ok) return answer.data as Data;
  // Without a problem body, the answer comes from the proxy or from no server at all.
  if (!isProblem(answer?.error)) throw new ApiError('server.unavailable');
  const retryAfter = Number(answer.response.headers.get('Retry-After'));
  throw new ApiError(
    answer.error.code,
    answer.error.errors,
    retryAfter > 0 ? retryAfter : undefined,
  );
}

function isProblem(error: unknown): error is Schema<'Problem'> {
  return typeof error === 'object' && error !== null && 'code' in error;
}

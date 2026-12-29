import type { Schema } from '@area/api-client';

/** A failed API call, carrying the error codes of the contract to translate. */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    /** Errors of single fields, from `errors[]` of the problem. */
    readonly fields: NonNullable<Schema<'Problem'>['errors']> = [],
  ) {
    super(code);
  }
}

/** Code of a failed call: the problem's `code`, or `server.unavailable` when nothing answered. */
export function errorCode(error: unknown): string {
  return error instanceof ApiError ? error.code : 'server.unavailable';
}

/** The body of a call that succeeded; throws the {@link ApiError} of any other answer. */
export async function bodyOrThrow<Data>(
  call: Promise<{ data?: Data; error?: Schema<'Problem'>; response: Response }>,
): Promise<Data> {
  const { data, error, response } = await call;
  if (!response.ok) {
    throw new ApiError(error?.code ?? 'unknown.default', error?.errors ?? []);
  }
  return data as Data;
}

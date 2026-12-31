import type { ApiClient, Schema } from '@area/api-client';

/** Email and password typed in the login or registration form. */
export interface Credentials {
  email: string;
  password: string;
}

/** Error codes of the API to show, for each field and for the whole form. */
export interface CredentialsErrors {
  email?: string;
  password?: string;
  form?: string;
  /** Seconds before another login is accepted, when a limit refused this one. */
  retryAfter?: number;
}

/** A login that waits for its second step. */
export type Challenge = Schema<'SecondStepRequired'>;

/** Outcome of {@link login}: a session, a challenge for {@link secondStep}, or a refusal. */
export type LoginResult =
  | { ok: true; token: string }
  | { ok: true; challenge: Challenge }
  | { ok: false; errors: CredentialsErrors };

/** Outcome of {@link secondStep}; `code` is the error code of a refusal. */
export type SecondStepResult = { ok: true; token: string } | { ok: false; code: string };

/** Outcome of {@link register}. */
export type RegisterResult = { ok: true } | { ok: false; errors: CredentialsErrors };

// Used when the server cannot be reached at all: the request never got an answer.
const UNREACHABLE: CredentialsErrors = { form: 'server.unavailable' };

/**
 * Turns an API problem into errors to show: the codes of `errors[]` go to their field (`/email`,
 * `/password`), anything else to the whole form.
 */
export function credentialsErrors(problem: Schema<'Problem'> | undefined): CredentialsErrors {
  if (!problem) {
    return { form: 'unknown.default' };
  }
  const errors: CredentialsErrors = {};
  for (const fieldError of problem.errors ?? []) {
    if (fieldError.field === '/email' || fieldError.field === '/password') {
      errors[fieldError.field === '/email' ? 'email' : 'password'] ??= fieldError.code;
    } else {
      errors.form ??= problem.code;
    }
  }
  if (!errors.email && !errors.password) {
    errors.form ??= problem.code;
  }
  return errors;
}

/** Opens a bearer session: the token comes back in the body, never in a cookie. */
export async function login(api: ApiClient, credentials: Credentials): Promise<LoginResult> {
  try {
    const { data, error, response } = await api.POST('/v1/auth/login', {
      body: { ...credentials, session: 'bearer' },
    });
    if (data && 'challenge' in data) {
      return { ok: true, challenge: data };
    }
    if (data?.token) {
      return { ok: true, token: data.token };
    }
    const retryAfter = Number(response.headers.get('Retry-After'));
    return {
      ok: false,
      errors: { ...credentialsErrors(error), ...(retryAfter > 0 && { retryAfter }) },
    };
  } catch {
    return { ok: false, errors: UNREACHABLE };
  }
}

/** Passes the second step of a challenge and opens a bearer session. */
export async function secondStep(
  api: ApiClient,
  proof: { challenge: string; method: Schema<'SecondStepMethod'> } & (
    | { code: string }
    | { credential: Record<string, unknown> }
  ),
): Promise<SecondStepResult> {
  try {
    const { data, error } = await api.POST('/v1/auth/login/second-step', {
      body: { ...proof, session: 'bearer' },
    });
    if (data?.token) {
      return { ok: true, token: data.token };
    }
    return { ok: false, code: error?.code ?? 'unknown.default' };
  } catch {
    return { ok: false, code: 'server.unavailable' };
  }
}

/** The options of the passkey request that answers a challenge. */
export async function secondStepPasskeyOptions(
  api: ApiClient,
  challenge: string,
): Promise<{ ok: true; publicKey: object } | { ok: false; code: string }> {
  try {
    const { data, error } = await api.POST('/v1/auth/login/passkey-options', {
      body: { challenge },
    });
    return data?.publicKey
      ? { ok: true, publicKey: data.publicKey }
      : { ok: false, code: error?.code ?? 'unknown.default' };
  } catch {
    return { ok: false, code: 'server.unavailable' };
  }
}

/** Creates an account; it can log in once the link sent by email is opened. */
export async function register(api: ApiClient, credentials: Credentials): Promise<RegisterResult> {
  try {
    const { data, error } = await api.POST('/v1/auth/register', { body: credentials });
    return data ? { ok: true } : { ok: false, errors: credentialsErrors(error) };
  } catch {
    return { ok: false, errors: UNREACHABLE };
  }
}

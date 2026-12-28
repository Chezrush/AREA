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
}

/** Outcome of {@link login}. */
export type LoginResult = { ok: true; token: string } | { ok: false; errors: CredentialsErrors };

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
    const { data, error } = await api.POST('/v1/auth/login', {
      body: { ...credentials, session: 'bearer' },
    });
    if (data && 'token' in data && data.token) {
      return { ok: true, token: data.token };
    }
    return { ok: false, errors: credentialsErrors(error) };
  } catch {
    return { ok: false, errors: UNREACHABLE };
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

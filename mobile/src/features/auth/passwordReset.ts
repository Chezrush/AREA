import type { ApiClient } from '@area/api-client';

import { type CredentialsErrors, credentialsErrors } from './auth';

/** Outcome of {@link requestPasswordReset} and {@link resetPassword}. */
export type ResetResult = { ok: true } | { ok: false; errors: CredentialsErrors };

const UNREACHABLE: ResetResult = { ok: false, errors: { form: 'server.unavailable' } };

/**
 * Asks for a reset link, in the language given. The server answers the same whether the address has
 * an account or not.
 */
export async function requestPasswordReset(
  api: ApiClient,
  email: string,
  language: string,
): Promise<ResetResult> {
  try {
    const { response, error } = await api.POST('/v1/auth/password-resets', {
      params: { header: { 'Accept-Language': language } },
      body: { email },
    });
    return response.ok ? { ok: true } : { ok: false, errors: credentialsErrors(error) };
  } catch {
    return UNREACHABLE;
  }
}

/** Chooses a new password with the token of the email. Every session of the account is closed. */
export async function resetPassword(
  api: ApiClient,
  token: string,
  password: string,
): Promise<ResetResult> {
  try {
    const { response, error } = await api.POST('/v1/auth/password-resets/confirm', {
      body: { token, password },
    });
    return response.ok ? { ok: true } : { ok: false, errors: credentialsErrors(error) };
  } catch {
    return UNREACHABLE;
  }
}

/**
 * The token of what the user pasted: the link of the reset email, or its token alone. `null` when
 * it is neither.
 */
export function resetTokenOf(pasted: string): string | null {
  const text = pasted.trim();
  const fromLink = /#token=([^&\s]+)/.exec(text)?.[1];
  if (fromLink) return fromLink;
  return /^[\w-]{20,256}$/.test(text) ? text : null;
}

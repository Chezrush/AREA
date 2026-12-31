import type { Schema } from '@area/api-client';
import { useMutation } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { ApiError, bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import type { Credentials, CredentialsErrors } from '@/features/auth/CredentialsForm';
import { useReplaceSession } from '@/features/auth/useSession';

/**
 * Logs in. The session is an `HttpOnly` cookie set by the server. An account with a second factor
 * gets a login challenge instead, for {@link useSecondStep}.
 */
export function useLogin() {
  const replaceSession = useReplaceSession();
  return useMutation({
    mutationFn: (credentials: Credentials) =>
      bodyOrThrow(api.POST('/v1/auth/login', { body: { ...credentials, session: 'cookie' } })),
    onSuccess: (result) => ('challenge' in result ? undefined : replaceSession(result.user)),
  });
}

/** Passes the second step of a login challenge and opens the session. */
export function useSecondStep() {
  const replaceSession = useReplaceSession();
  return useMutation({
    mutationFn: (proof: { challenge: string; method: Schema<'SecondStepMethod'>; code: string }) =>
      bodyOrThrow(
        api.POST('/v1/auth/login/second-step', { body: { ...proof, session: 'cookie' } }),
      ),
    onSuccess: ({ user }) => replaceSession(user),
  });
}

/** Creates an account. The confirmation email is in the language of the interface. */
export function useRegister() {
  const { i18n } = useTranslation();
  return useMutation({
    mutationFn: (credentials: Credentials) =>
      bodyOrThrow(
        api.POST('/v1/auth/register', {
          params: { header: { 'Accept-Language': i18n.language } },
          body: credentials,
        }),
      ),
  });
}

/** Confirms an account with the token received by email and the password of the registration. */
export function useConfirmEmail() {
  return useMutation({
    mutationFn: (body: { token: string; password: string }) =>
      bodyOrThrow(api.POST('/v1/auth/confirm', { body })),
  });
}

/** Logs out. A session that has already ended counts as a success. */
export function useLogout() {
  const replaceSession = useReplaceSession();
  return useMutation({
    mutationFn: () =>
      bodyOrThrow(api.POST('/v1/auth/logout')).catch((error: ApiError) => {
        if (error.code !== 'auth.unauthenticated') throw error;
      }),
    onSuccess: () => replaceSession(null),
  });
}

/** Sorts a refusal of the API by field, for the login and registration forms. */
export function credentialsErrors(error: unknown): CredentialsErrors {
  if (!(error instanceof ApiError)) return { form: 'unknown.default' };
  const codes = Object.fromEntries(error.fields.map(({ field, code }) => [field, code]));
  const errors: CredentialsErrors = {};
  if (codes['/email']) errors.email = codes['/email'];
  if (codes['/password']) errors.password = codes['/password'];
  return errors.email || errors.password ? errors : { form: error.code };
}

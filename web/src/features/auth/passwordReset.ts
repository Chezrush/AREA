import { useMutation } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import { useReplaceSession } from '@/features/auth/useSession';

/**
 * Asks for a reset link, in the language of the interface. The server answers the same whether the
 * address has an account or not.
 */
export function useRequestPasswordReset() {
  const { i18n } = useTranslation();
  return useMutation({
    mutationFn: (email: string) =>
      bodyOrThrow(
        api.POST('/v1/auth/password-resets', {
          params: { header: { 'Accept-Language': i18n.language } },
          body: { email },
        }),
      ),
  });
}

/** Chooses a new password with the token of the email. Every session of the account is closed. */
export function useResetPassword() {
  const replaceSession = useReplaceSession();
  return useMutation({
    mutationFn: (body: { token: string; password: string }) =>
      bodyOrThrow(api.POST('/v1/auth/password-resets/confirm', { body })),
    onSuccess: () => replaceSession(null),
  });
}

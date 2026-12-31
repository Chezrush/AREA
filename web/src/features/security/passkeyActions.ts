import { useMutation, useQueryClient } from '@tanstack/react-query';
import { bodyOrThrow } from '@/app/ApiError';
import { api } from '@/app/api';
import { createPasskey } from '@/features/auth/passkey';
import { useShowRecoveryCodes } from '@/features/security/recoveryCodes';
import { FACTORS_KEY } from '@/features/security/useFactors';
import { GUARDED_KEY, type Guard } from '@/features/security/useReauthentication';

function useReloadFactors() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: FACTORS_KEY });
}

/**
 * Makes a passkey on this device or a security key and stores it under a name. When it is the first
 * second factor, the recovery codes are shown. Nothing is sent once `signal` is aborted.
 */
export function useAddPasskey(guard: Guard) {
  const reload = useReloadFactors();
  const showRecoveryCodes = useShowRecoveryCodes();
  return useMutation({
    mutationKey: GUARDED_KEY,
    mutationFn: ({ name, signal }: { name: string; signal: AbortSignal }) =>
      // A ceremony is used once: after a re-authentication, all of it starts again.
      guard(async () => {
        signal.throwIfAborted();
        const { publicKey } = await bodyOrThrow(api.POST('/v1/auth/factors/passkeys/options'));
        signal.throwIfAborted();
        const credential = await createPasskey(publicKey, signal);
        signal.throwIfAborted();
        const added = await bodyOrThrow(
          api.POST('/v1/auth/factors/passkeys', { body: { name, credential } }),
        );
        // Here, and not in a callback of the caller, which would not run once the page is left.
        if (added.recoveryCodes) showRecoveryCodes(added.recoveryCodes);
        return added;
      }),
    // The recovery codes do not stay in the cache of the mutations.
    gcTime: 0,
    // Not awaited: the answer does not wait for the list.
    onSettled: () => void reload(),
  });
}

/** Renames a passkey. */
export function useRenamePasskey() {
  const reload = useReloadFactors();
  return useMutation({
    mutationFn: ({ id, name }: { id: string; name: string }) =>
      bodyOrThrow(
        api.PATCH('/v1/auth/factors/passkeys/{passkeyId}', {
          params: { path: { passkeyId: id } },
          body: { name },
        }),
      ),
    onSettled: reload,
  });
}

/** Removes a passkey. */
export function useDeletePasskey(guard: Guard) {
  const reload = useReloadFactors();
  return useMutation({
    mutationKey: GUARDED_KEY,
    mutationFn: (id: string) =>
      guard(() =>
        bodyOrThrow(
          api.DELETE('/v1/auth/factors/passkeys/{passkeyId}', {
            params: { path: { passkeyId: id } },
          }),
        ),
      ),
    onSettled: reload,
  });
}

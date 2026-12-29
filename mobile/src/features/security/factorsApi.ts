import type { Schema } from '@area/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { ApiError, bodyOrThrow } from '@/api/ApiError';
import { createPasskey } from '@/features/auth/passkey';
import { useSession } from '@/features/auth/SessionProvider';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

import { useShowRecoveryCodes } from './recoveryCodes';
import { GUARDED_KEY, type Guard } from './useReauthentication';

/** Stops an action whose screen is gone: nothing more may be asked or sent. */
export function throwIfAborted(signal: AbortSignal): void {
  if (signal.aborted) throw new ApiError('unknown.default');
}

/** The API client; the screens that use it only show while signed in to a server. */
function useApi() {
  const { api } = useSession();
  return () => {
    if (!api) throw new ApiError('unknown.default');
    return api;
  };
}

function useFactorsKey() {
  const { address } = useServerAddress();
  return ['factors', address] as const;
}

function useReloadFactors() {
  const queryClient = useQueryClient();
  const queryKey = useFactorsKey();
  return () => queryClient.invalidateQueries({ queryKey });
}

/**
 * The second factors of the account. No secret comes with them. Fails with the code
 * `server.unsupported` when the server is too old to have them.
 */
export function useFactors() {
  const api = useApi();
  return useQuery({
    queryKey: useFactorsKey(),
    queryFn: async ({ signal }): Promise<Schema<'Factors'>> => {
      const call = api().GET('/v1/auth/factors', { signal });
      const { response } = await call;
      if (response.status === 404 || response.status === 501) {
        throw new ApiError('server.unsupported');
      }
      return bodyOrThrow(call);
    },
  });
}

/**
 * Makes a passkey on this phone or a security key and stores it under a name. When it is the first
 * second factor, the recovery codes are shown. Nothing is sent once `signal` is aborted.
 */
export function useAddPasskey(guard: Guard) {
  const api = useApi();
  const { address } = useServerAddress();
  const reload = useReloadFactors();
  const showRecoveryCodes = useShowRecoveryCodes();
  return useMutation({
    mutationKey: GUARDED_KEY,
    mutationFn: ({ name, signal }: { name: string; signal: AbortSignal }) =>
      // A ceremony is used once: after a re-authentication, all of it starts again.
      guard(async () => {
        throwIfAborted(signal);
        const { publicKey } = await bodyOrThrow(api().POST('/v1/auth/factors/passkeys/options'));
        throwIfAborted(signal);
        const credential = await createPasskey(address, publicKey);
        throwIfAborted(signal);
        const added = await bodyOrThrow(
          api().POST('/v1/auth/factors/passkeys', { body: { name, credential } }),
        );
        // Here, and not in a callback of the caller, which would not run once the screen is left.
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
  const api = useApi();
  const reload = useReloadFactors();
  return useMutation({
    mutationFn: ({ id, name }: { id: string; name: string }) =>
      bodyOrThrow(
        api().PATCH('/v1/auth/factors/passkeys/{passkeyId}', {
          params: { path: { passkeyId: id } },
          body: { name },
        }),
      ),
    onSettled: reload,
  });
}

/** Removes a passkey. */
export function useDeletePasskey(guard: Guard) {
  const api = useApi();
  const reload = useReloadFactors();
  return useMutation({
    mutationKey: GUARDED_KEY,
    mutationFn: (id: string) =>
      guard(() =>
        bodyOrThrow(
          api().DELETE('/v1/auth/factors/passkeys/{passkeyId}', {
            params: { path: { passkeyId: id } },
          }),
        ),
      ),
    onSettled: reload,
  });
}

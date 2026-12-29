import { useQueryClient } from '@tanstack/react-query';

import { useSession } from '@/features/auth/SessionProvider';

/** Where the recovery codes wait in the query cache until the user has saved them. */
export const RECOVERY_CODES_KEY = ['recovery-codes'];

/** Recovery codes, and the session that asked for them. */
export interface RecoveryCodes {
  sessionKey: object;
  codes: string[];
}

/**
 * Gives a function that hands recovery codes to {@link PendingRecoveryCodes}. It works even once the
 * component that asked for them is gone: the server does not give them twice.
 */
export function useShowRecoveryCodes(): (codes: string[]) => void {
  const queryClient = useQueryClient();
  const { sessionKey } = useSession();
  return (codes) => {
    queryClient.setQueryData(RECOVERY_CODES_KEY, { sessionKey, codes });
  };
}

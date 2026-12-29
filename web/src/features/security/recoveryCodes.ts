import { useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth/useSession';

/** Where the recovery codes wait in the query cache until the user has saved them. */
export const RECOVERY_CODES_KEY = ['recovery-codes'];

/** Recovery codes, and who they belong to. */
export interface RecoveryCodes {
  userId: string;
  codes: string[];
}

/**
 * Gives a function that hands recovery codes to {@link PendingRecoveryCodes}. It works even once the
 * component that asked for them is gone: the server does not give them twice.
 */
export function useShowRecoveryCodes(): (codes: string[]) => void {
  const queryClient = useQueryClient();
  const { data: user } = useSession();
  return (codes) => {
    if (user) queryClient.setQueryData(RECOVERY_CODES_KEY, { userId: user.id, codes });
  };
}

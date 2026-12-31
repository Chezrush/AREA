import { skipToken, useQuery, useQueryClient } from '@tanstack/react-query';

import { useSession } from '@/features/auth/SessionProvider';

import { RecoveryCodesDialog } from './RecoveryCodesDialog';
import { RECOVERY_CODES_KEY, type RecoveryCodes } from './recoveryCodes';

/**
 * Shows the recovery codes the server has just given, on whichever screen the user is by then. It
 * stands above the screens, so that leaving the one that asked for them does not lose them.
 */
export function PendingRecoveryCodes() {
  const queryClient = useQueryClient();
  const { sessionKey } = useSession();
  const { data } = useQuery<RecoveryCodes | null>({
    queryKey: RECOVERY_CODES_KEY,
    queryFn: skipToken,
    gcTime: Number.POSITIVE_INFINITY,
    // Kept as the same object: a copy would lose the identity of the session.
    structuralSharing: false,
  });

  // Codes that arrive after a change of user are not for the new one.
  if (!data || data.sessionKey !== sessionKey) return null;
  return (
    <RecoveryCodesDialog
      codes={data.codes}
      onClose={() => queryClient.setQueryData(RECOVERY_CODES_KEY, null)}
    />
  );
}

import { skipToken, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth/useSession';
import { RecoveryCodesDialog } from '@/features/security/RecoveryCodesDialog';
import { RECOVERY_CODES_KEY, type RecoveryCodes } from '@/features/security/recoveryCodes';

/**
 * Shows the recovery codes the server has just given, on whichever page the user is by then. It
 * stands above the pages, so that leaving the one that asked for them does not lose them.
 */
export function PendingRecoveryCodes() {
  const queryClient = useQueryClient();
  const { data: user } = useSession();
  const { data } = useQuery<RecoveryCodes | null>({
    queryKey: RECOVERY_CODES_KEY,
    queryFn: skipToken,
    gcTime: Number.POSITIVE_INFINITY,
  });

  // Codes that arrive after a change of user are not for the new one.
  if (!data || data.userId !== user?.id) return null;
  return (
    <RecoveryCodesDialog
      codes={data.codes}
      onClose={() => queryClient.setQueryData(RECOVERY_CODES_KEY, null)}
    />
  );
}

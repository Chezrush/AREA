import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';

import { useSession } from './SessionProvider';

/**
 * Empties the query cache when a session ends, by a logout, an expiry or another server: the next
 * user of the phone must not see what the last one loaded or was given.
 */
export function useForgetOnSignOut(): void {
  const queryClient = useQueryClient();
  const { signedIn } = useSession();
  const wasSignedIn = useRef(signedIn);

  useEffect(() => {
    if (wasSignedIn.current && !signedIn) queryClient.clear();
    wasSignedIn.current = signedIn;
  }, [signedIn, queryClient]);
}

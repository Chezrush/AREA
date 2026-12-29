import { useState } from 'react';

import { ApiError } from '@/api/ApiError';

import { ReauthenticationDialog } from './ReauthenticationDialog';

/** The user closed the re-authentication dialog: the action did not happen, and nothing is wrong. */
export class ReauthenticationCancelled extends Error {}

/** Runs a sensitive account action, after a new proof of identity when the server asks for one. */
export type Guard = <Result>(action: () => Promise<Result>) => Promise<Result>;

interface Waiting {
  confirm: () => void;
  cancel: () => void;
}

/**
 * Handles `auth.reauthentication_required`. {@link Guard} runs an action; on that refusal it shows
 * `dialog`, then runs the action once more. The screen has to render `dialog`.
 *
 * @param hasPasskey - The account has a passkey that this phone can use, which the dialog offers.
 */
export function useReauthentication(hasPasskey: boolean) {
  const [waiting, setWaiting] = useState<Waiting>();

  const guard: Guard = async (action) => {
    try {
      return await action();
    } catch (error) {
      if (!(error instanceof ApiError && error.code === 'auth.reauthentication_required')) {
        throw error;
      }
    }
    await new Promise<void>((resolve, reject) => {
      setWaiting({
        confirm: () => resolve(),
        cancel: () => reject(new ReauthenticationCancelled()),
      });
    });
    return action();
  };

  const close = (answer: () => void) => {
    setWaiting(undefined);
    answer();
  };

  return {
    guard,
    dialog: waiting && (
      <ReauthenticationDialog
        hasPasskey={hasPasskey}
        onConfirmed={() => close(waiting.confirm)}
        onCancel={() => close(waiting.cancel)}
      />
    ),
  };
}

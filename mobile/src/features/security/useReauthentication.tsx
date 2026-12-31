import { useEffect, useRef, useState } from 'react';

import { ApiError } from '@/api/ApiError';

import { ReauthenticationDialog } from './ReauthenticationDialog';

/** The user left the re-authentication dialog: the action did not happen, and nothing is wrong. */
export class ReauthenticationCancelled extends Error {}

/** Key of the mutations that go through {@link Guard}: one of them at a time. */
export const GUARDED_KEY = ['factors', 'guarded'];

/** Runs a sensitive account action, after a new proof of identity when the server asks for one. */
export type Guard = <Result>(action: () => Promise<Result>) => Promise<Result>;

interface Waiting {
  answer: Promise<void>;
  confirm: () => void;
  cancel: () => void;
}

function wait(): Waiting {
  let confirm = () => {};
  let cancel = () => {};
  const answer = new Promise<void>((resolve, reject) => {
    confirm = () => resolve();
    cancel = () => reject(new ReauthenticationCancelled());
  });
  return { answer, confirm, cancel };
}

/**
 * Handles `auth.reauthentication_required`. {@link Guard} runs an action; on that refusal it shows
 * `dialog`, then runs the action once more. Actions refused together share one dialog. The screen
 * has to render `dialog`; leaving it cancels them.
 *
 * @param hasPasskey - The account has a passkey that this phone can use, which the dialog offers.
 */
export function useReauthentication(hasPasskey: boolean) {
  const [isAsking, setAsking] = useState(false);
  const waiting = useRef<Waiting>(null);
  const isGone = useRef(false);

  const close = (answer: 'confirm' | 'cancel') => {
    waiting.current?.[answer]();
    waiting.current = null;
    setAsking(false);
  };

  // A promise that nobody can answer any more would keep its mutation alive for ever.
  useEffect(() => {
    isGone.current = false;
    return () => {
      isGone.current = true;
      waiting.current?.cancel();
      waiting.current = null;
    };
  }, []);

  const guard: Guard = async (action) => {
    try {
      return await action();
    } catch (error) {
      if (!(error instanceof ApiError && error.code === 'auth.reauthentication_required')) {
        throw error;
      }
    }
    if (isGone.current) throw new ReauthenticationCancelled();
    waiting.current ??= wait();
    setAsking(true);
    await waiting.current.answer;
    return action();
  };

  return {
    guard,
    dialog: isAsking ? (
      <ReauthenticationDialog
        hasPasskey={hasPasskey}
        onConfirmed={() => close('confirm')}
        onCancel={() => close('cancel')}
      />
    ) : null,
  };
}

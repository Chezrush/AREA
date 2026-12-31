import { act, renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/app/ApiError';
import { ReauthenticationCancelled, useReauthentication } from './useReauthentication';

/** An action that the server refuses once, for lack of a recent proof. */
function stale(result: string) {
  return vi
    .fn<() => Promise<string>>()
    .mockRejectedValueOnce(new ApiError('auth.reauthentication_required'))
    .mockResolvedValue(result);
}

describe('useReauthentication', () => {
  it('asks once for two actions refused together, then runs both again', async () => {
    const { result } = renderHook(() => useReauthentication(false));
    const actions = [stale('first'), stale('second')];
    let done: Promise<string[]> = Promise.resolve([]);

    await act(async () => {
      done = Promise.all(actions.map((action) => result.current.guard(action)));
    });
    await act(async () => (result.current.dialog || undefined)?.props.onConfirmed());

    await expect(done).resolves.toEqual(['first', 'second']);
    expect(result.current.dialog).toBe(false);
  });

  it('cancels what waits when the page is left', async () => {
    const { result, unmount } = renderHook(() => useReauthentication(false));
    const action = stale('never');
    let done: Promise<unknown> = Promise.resolve();
    await act(async () => {
      done = result.current.guard(action).catch((error: unknown) => error);
    });

    unmount();

    await expect(done).resolves.toBeInstanceOf(ReauthenticationCancelled);
    expect(action).toHaveBeenCalledOnce();
  });

  it('asks nothing once the page is gone', async () => {
    const { result, unmount } = renderHook(() => useReauthentication(false));
    const { guard } = result.current;
    unmount();

    await expect(guard(stale('never'))).rejects.toBeInstanceOf(ReauthenticationCancelled);
  });
});

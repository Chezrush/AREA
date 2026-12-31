import type { ApiClient } from '@area/api-client';
import { useQueryClient } from '@tanstack/react-query';
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';

import { createAreaApi } from '@/api/client';
import { useServerAddress } from '@/features/server/ServerAddressProvider';

import { clearSessionToken, loadSessionToken, saveSessionToken } from './sessionStore';

/** What {@link useSession} returns. */
export interface SessionState {
  /** `true` while a session token is saved. */
  signedIn: boolean;
  /** Another object for each session: what one user waits for is never shown to the next. */
  sessionKey: object;
  /** `false` until the saved token has been read at start up. */
  ready: boolean;
  /** Client of the configured server, sending the session token; `null` without a server. */
  api: ApiClient | null;
  /** Why the last session ended without a logout, as an API error code, such as `auth.unauthenticated`. */
  endedBecause: string | null;
  /** Saves the token of a new session. */
  signIn: (token: string) => Promise<void>;
  /** Forgets the session on the phone; `because` says why when the user did not ask for it. */
  signOut: (because?: string) => Promise<void>;
}

const SessionContext = createContext<SessionState | null>(null);

/** Props of {@link SessionProvider}. */
export interface SessionProviderProps {
  children: ReactNode;
}

/**
 * Holds the session token and the API client of the configured server. A `401` on a request that
 * carried the token ends the session, except the refusal of a wrong password or second-step code
 * asked while signed in (`auth.invalid_credentials`, `auth.invalid_second_step`); so does changing
 * the server, since the token belongs to the previous one.
 */
export function SessionProvider({ children }: SessionProviderProps) {
  const { address } = useServerAddress();
  const queryClient = useQueryClient();
  const [token, setToken] = useState<string | null>(null);
  const [ready, setReady] = useState(false);
  const [endedBecause, setEndedBecause] = useState<string | null>(null);
  // The client reads the token on each request, without being created again.
  const tokenRef = useRef<string | null>(null);
  const previousAddress = useRef(address);

  useEffect(() => {
    let active = true;
    loadSessionToken()
      // An unreadable store is treated like a signed-out phone.
      .catch(() => null)
      .then((saved) => {
        if (active) {
          tokenRef.current = saved;
          setToken(saved);
          setReady(true);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const signIn = useCallback(async (next: string) => {
    await saveSessionToken(next);
    tokenRef.current = next;
    setEndedBecause(null);
    setToken(next);
  }, []);

  const signOut = useCallback(async (because?: string) => {
    tokenRef.current = null;
    setEndedBecause(because ?? null);
    setToken(null);
    await clearSessionToken();
  }, []);

  useEffect(() => {
    if (previousAddress.current !== null && previousAddress.current !== address) {
      void signOut();
    }
    previousAddress.current = address;
  }, [address, signOut]);

  // What was read, sent or given for one account is never shown to the next one.
  useEffect(() => {
    if (ready && token === null) queryClient.clear();
  }, [ready, token, queryClient]);

  const api = useMemo(() => {
    if (!address) {
      return null;
    }
    const client = createAreaApi(address, () => tokenRef.current);
    client.use({
      async onResponse({ request, response }) {
        if (response.status !== 401 || !request.headers.has('Authorization')) return;
        // The clone leaves the body to the caller. A body that cannot be read ends the session.
        const problem = (await response
          .clone()
          .json()
          .catch(() => null)) as { code?: unknown } | null;
        if (
          problem?.code !== 'auth.invalid_credentials' &&
          problem?.code !== 'auth.invalid_second_step'
        ) {
          void signOut('auth.unauthenticated');
        }
      },
    });
    return client;
  }, [address, signOut]);

  // biome-ignore lint/correctness/useExhaustiveDependencies: a new key for each token and server.
  const sessionKey = useMemo(() => ({}), [token, address]);

  const value = useMemo(
    () => ({ signedIn: token !== null, sessionKey, ready, api, endedBecause, signIn, signOut }),
    [token, sessionKey, ready, api, endedBecause, signIn, signOut],
  );

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

/** The session and the API client. Use inside {@link SessionProvider}. */
export function useSession(): SessionState {
  const state = useContext(SessionContext);
  if (!state) {
    throw new Error('useSession must be used inside SessionProvider');
  }
  return state;
}

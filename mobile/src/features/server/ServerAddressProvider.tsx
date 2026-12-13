import { createContext, type ReactNode, useCallback, useContext, useEffect, useState } from 'react';

import { loadServerAddress, saveServerAddress } from './serverAddressStore';

/** What {@link useServerAddress} returns. */
export interface ServerAddressState {
  /** The saved address, or `null` when none is saved yet. */
  address: string | null;
  /** `false` until the saved address has been read at start up. */
  ready: boolean;
  /** Saves a checked address and makes it the current one. */
  setAddress: (address: string) => Promise<void>;
}

const ServerAddressContext = createContext<ServerAddressState | null>(null);

/** Props of {@link ServerAddressProvider}. */
export interface ServerAddressProviderProps {
  children: ReactNode;
}

/** Reads the saved server address once at start up and shares it with every screen. */
export function ServerAddressProvider({ children }: ServerAddressProviderProps) {
  const [address, setCurrent] = useState<string | null>(null);
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    loadServerAddress()
      // An unreadable store is treated like a first launch: the user enters the address again.
      .catch(() => null)
      .then((saved) => {
        if (active) {
          setCurrent(saved);
          setReady(true);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const setAddress = useCallback(async (next: string) => {
    await saveServerAddress(next);
    setCurrent(next);
  }, []);

  return (
    <ServerAddressContext.Provider value={{ address, ready, setAddress }}>
      {children}
    </ServerAddressContext.Provider>
  );
}

/** The current server address and the way to change it. Use inside {@link ServerAddressProvider}. */
export function useServerAddress(): ServerAddressState {
  const state = useContext(ServerAddressContext);
  if (!state) {
    throw new Error('useServerAddress must be used inside ServerAddressProvider');
  }
  return state;
}

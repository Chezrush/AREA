import { createContext, type ReactNode, useCallback, useContext, useEffect, useState } from 'react';

import {
  applyThemePreference,
  loadThemePreference,
  saveThemePreference,
  type ThemePreference,
} from './themePreference';

/** What {@link useThemePreference} returns. */
export interface ThemePreferenceState {
  preference: ThemePreference;
  /** `false` until the saved choice has been read at start up. */
  ready: boolean;
  /** Applies a choice at once, then saves it. */
  setPreference: (preference: ThemePreference) => Promise<void>;
}

const ThemePreferenceContext = createContext<ThemePreferenceState | null>(null);

/** Props of {@link ThemePreferenceProvider}. */
export interface ThemePreferenceProviderProps {
  children: ReactNode;
}

/** Reads the chosen theme once at start up and applies it to the app. */
export function ThemePreferenceProvider({ children }: ThemePreferenceProviderProps) {
  const [preference, setCurrent] = useState<ThemePreference>('system');
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let active = true;
    loadThemePreference()
      // An unreadable store is treated like a first launch: the app follows the phone.
      .catch(() => 'system' as const)
      .then((saved) => {
        if (active) {
          applyThemePreference(saved);
          setCurrent(saved);
          setReady(true);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const setPreference = useCallback(async (next: ThemePreference) => {
    applyThemePreference(next);
    setCurrent(next);
    await saveThemePreference(next);
  }, []);

  return (
    <ThemePreferenceContext.Provider value={{ preference, ready, setPreference }}>
      {children}
    </ThemePreferenceContext.Provider>
  );
}

/** The chosen theme and the way to change it. Use inside {@link ThemePreferenceProvider}. */
export function useThemePreference(): ThemePreferenceState {
  const state = useContext(ThemePreferenceContext);
  if (!state) {
    throw new Error('useThemePreference must be used inside ThemePreferenceProvider');
  }
  return state;
}

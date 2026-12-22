import { createContext, type ReactNode, use, useLayoutEffect, useState } from 'react';

/** What the user picked. `system` follows the preference of the operating system. */
export type ThemeChoice = 'system' | 'light' | 'dark';

/** Props of {@link ThemeProvider}. */
export interface ThemeProviderProps {
  children: ReactNode;
  /** Used when nothing is stored. */
  defaultTheme?: ThemeChoice;
  /** Key of `localStorage` that keeps the choice; `null` keeps nothing. */
  storageKey?: string | null;
}

interface ThemeState {
  theme: ThemeChoice;
  setTheme: (theme: ThemeChoice) => void;
}

const ThemeContext = createContext<ThemeState | null>(null);

function isChoice(value: unknown): value is ThemeChoice {
  return value === 'system' || value === 'light' || value === 'dark';
}

// Storage can be blocked by the browser settings; the choice then lasts as long as the page.
function read(key: string | null): ThemeChoice | null {
  if (key === null) return null;
  try {
    const stored = window.localStorage.getItem(key);
    return isChoice(stored) ? stored : null;
  } catch {
    return null;
  }
}

function write(key: string, theme: ThemeChoice): void {
  try {
    window.localStorage.setItem(key, theme);
  } catch {
    // Nothing to do: see `read`.
  }
}

/**
 * Applies the theme to the whole document through `data-theme` on `<html>`, which `tokens.css`
 * reads. With `system` the attribute is absent and `prefers-color-scheme` decides. Mount it once.
 */
export function ThemeProvider({
  children,
  defaultTheme = 'system',
  storageKey = 'area.theme',
}: ThemeProviderProps) {
  const [theme, setState] = useState<ThemeChoice>(() => read(storageKey) ?? defaultTheme);

  useLayoutEffect(() => {
    const root = document.documentElement;
    if (theme === 'system') delete root.dataset.theme;
    else root.dataset.theme = theme;
  }, [theme]);

  const setTheme = (next: ThemeChoice) => {
    setState(next);
    if (storageKey !== null) write(storageKey, next);
  };

  return <ThemeContext value={{ theme, setTheme }}>{children}</ThemeContext>;
}

/** The current choice and its setter. Throws outside a {@link ThemeProvider}. */
export function useTheme(): ThemeState {
  const state = use(ThemeContext);
  if (state === null) throw new Error('useTheme needs a ThemeProvider');
  return state;
}

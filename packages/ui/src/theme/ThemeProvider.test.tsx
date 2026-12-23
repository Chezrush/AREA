import { act, cleanup, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ThemeProvider, type ThemeProviderProps, useTheme } from './ThemeProvider';

const root = document.documentElement;

function renderTheme(props: Omit<ThemeProviderProps, 'children'> = {}) {
  return renderHook(useTheme, {
    wrapper: ({ children }: { children: ReactNode }) => (
      <ThemeProvider {...props}>{children}</ThemeProvider>
    ),
  });
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  localStorage.clear();
  delete root.dataset.theme;
});

describe('ThemeProvider', () => {
  it('leaves the choice to the system by default', () => {
    const { result } = renderTheme();
    expect(result.current.theme).toBe('system');
    expect(root.dataset.theme).toBeUndefined();
  });

  it('applies and keeps a choice, then goes back to the system', () => {
    const { result } = renderTheme();
    act(() => result.current.setTheme('dark'));
    expect(root.dataset.theme).toBe('dark');
    expect(localStorage.getItem('area.theme')).toBe('dark');
    act(() => result.current.setTheme('system'));
    expect(root.dataset.theme).toBeUndefined();
  });

  it('restores the stored choice', () => {
    localStorage.setItem('area.theme', 'light');
    renderTheme({ defaultTheme: 'dark' });
    expect(root.dataset.theme).toBe('light');
  });

  it('ignores a stored value that is not a theme', () => {
    localStorage.setItem('area.theme', 'sepia');
    renderTheme({ defaultTheme: 'dark' });
    expect(root.dataset.theme).toBe('dark');
  });

  it('stores nothing without a key', () => {
    const { result } = renderTheme({ storageKey: null });
    act(() => result.current.setTheme('dark'));
    expect(localStorage.length).toBe(0);
  });

  it('works when the browser blocks storage', () => {
    const blocked = () => {
      throw new Error('blocked');
    };
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(blocked);
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(blocked);
    const { result } = renderTheme();
    act(() => result.current.setTheme('dark'));
    expect(root.dataset.theme).toBe('dark');
  });

  it('refuses a consumer outside a provider', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    expect(() => renderHook(useTheme)).toThrow('ThemeProvider');
  });
});

import type { ThemeChoice } from '@area/ui';

/**
 * The only script of the public pages: the light or dark theme that the visitor picked. It is loaded
 * before the page is drawn, so that the other theme never flashes. Without it, the page follows the system.
 * The choice is stored as `ThemeProvider` of `@area/ui` does: the application opens in the same theme.
 */
const KEY = 'area.theme';
const root = document.documentElement;
const system = window.matchMedia('(prefers-color-scheme: dark)');

function stored(): string | null {
  try {
    return window.localStorage.getItem(KEY);
  } catch {
    // Storage can be blocked by the browser settings; the choice then lasts as long as the page.
    return null;
  }
}

function apply(theme: string | null) {
  if (theme === 'light' || theme === 'dark') root.dataset.theme = theme;
  else delete root.dataset.theme;
}

const isDark = () => (root.dataset.theme ?? (system.matches ? 'dark' : 'light')) === 'dark';

const button = () => document.querySelector('[data-theme-switch]');
const announce = () => button()?.setAttribute('aria-pressed', String(isDark()));

function toggle() {
  const next = isDark() ? 'light' : 'dark';
  // Back to what the system shows: the page follows it again.
  const choice: ThemeChoice = (next === 'dark') === system.matches ? 'system' : next;
  apply(choice);
  announce();
  try {
    window.localStorage.setItem(KEY, choice);
  } catch {
    // See `stored`.
  }
}

apply(stored());
system.addEventListener('change', announce);
document.addEventListener('DOMContentLoaded', () => {
  announce();
  button()?.addEventListener('click', toggle);
});

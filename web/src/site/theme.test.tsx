import { ThemeProvider } from '@area/ui';
import { cleanup, render } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

const root = document.documentElement;

/** Opens a public page on a system that prefers the dark theme, or the light one. */
async function open(isSystemDark: boolean) {
  vi.stubGlobal('matchMedia', () => ({ matches: isSystemDark, addEventListener: () => {} }));
  document.body.innerHTML = '<button type="button" data-theme-switch></button>';
  let ready = () => {};
  vi.spyOn(document, 'addEventListener').mockImplementationOnce((_, listener) => {
    ready = listener as () => void;
  });
  vi.resetModules();
  await import('./theme');
  // Applied before the page is ready: nothing is drawn in the other theme.
  const atOnce = root.dataset.theme;
  ready();
  const button = document.querySelector('button');
  if (button === null) throw new Error('no button');
  return { button, atOnce };
}

beforeEach(() => window.localStorage.clear());
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  delete root.dataset.theme;
  document.body.innerHTML = '';
});

it('follows the system until the visitor picks a theme, and keeps the choice', async () => {
  const { button, atOnce } = await open(false);
  expect(atOnce).toBeUndefined();
  expect(button).toHaveAttribute('aria-pressed', 'false');

  button.click();
  expect(root.dataset.theme).toBe('dark');
  expect(button).toHaveAttribute('aria-pressed', 'true');

  delete root.dataset.theme;
  expect((await open(false)).atOnce).toBe('dark');
});

it('follows the system again once the visitor goes back to its theme', async () => {
  const { button } = await open(true);
  button.click();
  expect(root.dataset.theme).toBe('light');
  button.click();
  expect(root.dataset.theme).toBeUndefined();
  expect(button).toHaveAttribute('aria-pressed', 'true');
});

it('gives its choice to the application', async () => {
  const { button } = await open(false);
  button.click();
  delete root.dataset.theme;
  render(<ThemeProvider>{null}</ThemeProvider>);
  expect(root.dataset.theme).toBe('dark');
});

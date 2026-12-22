import { describe, expect, it } from 'vitest';
import { buildCss } from './css.ts';
import { dark, duration, light, reducedDuration } from './source.ts';
import { theme } from './tokens.ts';

describe('design tokens', () => {
  it('declares the same colours in both themes', () => {
    expect(Object.keys(dark)).toEqual(Object.keys(light));
  });

  it('writes the dark theme both for data-theme and for the system preference', () => {
    const css = buildCss();
    const declaration = `--area-ground: ${dark.ground};`;
    expect(css.split(declaration)).toHaveLength(3);
    expect(css).toContain(':root:not([data-theme="light"])');
  });

  it('gives every duration a value for reduced motion', () => {
    expect(Object.keys(reducedDuration)).toEqual(Object.keys(duration));
  });

  it('exposes camelCase names to TypeScript', () => {
    expect(theme.light.ink2).toBe(light['ink-2']);
    expect(theme.dark.accentSoft).toBe(dark['accent-soft']);
  });
});

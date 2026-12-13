import { describe, expect, it } from 'vitest';
import tokensCss from './tokens.css?raw';

function colorToken(name: string): string {
  const value = new RegExp(`--color-${name}:\\s*(#[0-9a-f]{6});`, 'i').exec(tokensCss)?.[1];
  if (!value) throw new Error(`--color-${name} is missing from tokens.css`);
  return value;
}

// Relative luminance and contrast ratio, as defined by WCAG 2.2.
function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((start) => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(foreground: string, background: string): number {
  const [light, dark] = [luminance(foreground), luminance(background)].sort((a, b) => b - a);
  return ((light ?? 0) + 0.05) / ((dark ?? 0) + 0.05);
}

const TEXT = 4.5; // WCAG 1.4.3, normal text.
const NON_TEXT = 3; // WCAG 1.4.11, focus rings, borders and controls.

describe('design tokens', () => {
  it.each([
    ['text', 'background', TEXT],
    ['text', 'surface', TEXT],
    ['text-muted', 'background', TEXT],
    ['primary', 'background', TEXT],
    ['on-primary', 'primary', TEXT],
    ['accent', 'background', NON_TEXT],
    ['accent', 'surface', NON_TEXT],
    ['text-muted', 'surface', NON_TEXT],
  ])('%s on %s reaches %s:1', (foreground, background, minimum) => {
    expect(contrast(colorToken(foreground), colorToken(background))).toBeGreaterThanOrEqual(
      minimum,
    );
  });
});

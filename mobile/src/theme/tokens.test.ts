import { describe, expect, it } from '@jest/globals';

import { tokens } from './tokens';

// Relative luminance and contrast ratio, as defined by WCAG 2.2.
function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((start) => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(foreground: string, background: string): number {
  const [light = 0, dark = 0] = [luminance(foreground), luminance(background)].sort(
    (a, b) => b - a,
  );
  return (light + 0.05) / (dark + 0.05);
}

const TEXT = 4.5; // WCAG 1.4.3, normal text.
const NON_TEXT = 3; // WCAG 1.4.11, focus rings, borders and controls.

describe('tokens', () => {
  it.each([
    ['colorText', 'colorBackground', TEXT],
    ['colorText', 'colorSurface', TEXT],
    ['colorTextMuted', 'colorBackground', TEXT],
    ['colorPrimary', 'colorBackground', TEXT],
    ['colorOnPrimary', 'colorPrimary', TEXT],
    ['colorAccent', 'colorBackground', NON_TEXT],
    ['colorAccent', 'colorSurface', NON_TEXT],
    ['colorTextMuted', 'colorSurface', NON_TEXT],
  ] as const)('%s on %s reaches %s:1', (foreground, background, minimum) => {
    expect(contrast(tokens[foreground], tokens[background])).toBeGreaterThanOrEqual(minimum);
  });
});

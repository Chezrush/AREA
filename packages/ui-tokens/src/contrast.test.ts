import { describe, expect, it } from 'vitest';
import { palette, theme } from './tokens.ts';

type Colour = keyof typeof theme.light | keyof typeof palette;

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
const NON_TEXT = 3; // WCAG 1.4.11, borders and controls.

const pairs: [Colour, Colour, number][] = [
  ['ink', 'ground', TEXT],
  ['ink', 's1', TEXT],
  ['ink', 's2', TEXT],
  ['ink2', 'ground', TEXT],
  ['ink2', 's1', TEXT],
  ['ink2', 's2', TEXT],
  ['onAccent', 'accent', TEXT],
  ['onAccentSoft', 'accentSoft', TEXT],
  ['danger', 'ground', TEXT],
  ['danger', 's1', TEXT],
  ['danger', 'dangerSoft', TEXT],
  ['ink', 'dangerSoft', TEXT],
  ['success', 'successSoft', TEXT],
  ['ink', 'successSoft', TEXT],
  ['warning', 'warningSoft', TEXT],
  ['offInk', 'off', TEXT],
  ['cassis', 'mandarine', TEXT],
  ['cassis', 'curacao', TEXT],
  ['cassis', 'litchi', TEXT],
  ['cassis', 'pistache', TEXT],
  ['cassis', 'grenadine', TEXT],
  ['orgeat', 'cassis', TEXT],
  ['edge', 'ground', NON_TEXT],
  ['edge', 's1', NON_TEXT],
  ['edge', 's2', NON_TEXT],
];

describe.each(['light', 'dark'] as const)('contrast of the %s theme', (name) => {
  it.each(pairs)('%s on %s reaches %s:1', (foreground, background, minimum) => {
    const colours: Record<Colour, string> = { ...palette, ...theme[name] };
    expect(contrast(colours[foreground], colours[background])).toBeGreaterThanOrEqual(minimum);
  });
});

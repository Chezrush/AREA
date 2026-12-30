import { palette, theme } from '@area/ui-tokens';
import { describe, expect, it } from '@jest/globals';

type Color = keyof (typeof theme)['light'];

/** Relative luminance of a `#RRGGBB` colour, as WCAG 2 defines it. */
function luminance(hex: string): number {
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((start) => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(one: string, other: string): number {
  const [light = 0, dark = 0] = [luminance(one), luminance(other)].sort((a, b) => b - a);
  return (light + 0.05) / (dark + 0.05);
}

/** The texts of the screens on the grounds of a theme. */
const written: [text: Color, ground: Color][] = [
  ['ink', 'ground'],
  ['ink', 's1'],
  ['ink', 's2'],
  ['ink2', 'ground'],
  ['ink2', 's1'],
  ['ink2', 's2'],
  ['onAccent', 'accent'],
  ['danger', 'ground'],
  ['ink', 'dangerSoft'],
  ['ink', 'successSoft'],
  ['ink', 'warningSoft'],
];

describe.each(['light', 'dark'] as const)('%s theme', (scheme) => {
  it.each(written)('writes %s on %s with a contrast of at least 4.5:1', (text, ground) => {
    expect(contrast(theme[scheme][text], theme[scheme][ground])).toBeGreaterThanOrEqual(4.5);
  });
});

describe('the state of a run', () => {
  it.each(['grenadine', 'pistache', 'orgeat'] as const)('is readable on %s', (syrup) => {
    expect(contrast(palette.cassis, palette[syrup])).toBeGreaterThanOrEqual(4.5);
  });
});

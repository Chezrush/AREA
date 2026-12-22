/**
 * Design tokens shared with the web client (`web/src/styles/tokens.css`, `docs/en/ui/design-system.md`):
 * same names in camelCase, same values. Sizes are density-independent pixels; text sizes still scale
 * with the system font size.
 */
export const tokens = {
  colorBackground: '#FAFAFA',
  colorSurface: '#E3F2FD',
  colorText: '#686963',
  colorTextMuted: '#667774',
  colorPrimary: '#C24A56',
  colorOnPrimary: '#FFFFFF',
  colorAccent: '#DB5461',
  colorDecorative: '#8AA29E',
  fontSizeSm: 14,
  fontSizeMd: 16,
  fontSizeLg: 20,
  fontSizeXl: 28,
  lineHeight: 1.5,
  space1: 4,
  space2: 8,
  space3: 12,
  space4: 16,
  space6: 24,
  space8: 32,
  radiusSm: 4,
  radiusMd: 8,
  targetMin: 48,
} as const;

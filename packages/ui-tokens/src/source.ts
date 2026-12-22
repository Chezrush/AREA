/**
 * The single source of the design tokens, transcribed from the design handover
 * (`design/design-system/passation/`). Edit this file, then run `pnpm run gen`: `tokens.css` and
 * `tokens.ts` are generated from it. Names are the CSS ones without their prefix.
 */

/** Raw colours of the "Sirop" palette, the same in both themes. */
export const palette = {
  mandarine: '#FF7A1A',
  'mandarine-cote': '#C64C00',
  curacao: '#62C6FF',
  'curacao-cote': '#2488C4',
  litchi: '#FFB0C3',
  'litchi-cote': '#DC7891',
  pistache: '#D2F045',
  'pistache-cote': '#98B413',
  grenadine: '#FF3B54',
  'grenadine-cote': '#B40E29',
  orgeat: '#FFF7F2',
  'orgeat-cote': '#E2C2BB',
  cassis: '#25060F',
  'cassis-cote': '#0E0105',
} as const;

/** Colours of the light theme. */
export const light = {
  ground: '#FFECEC',
  ink: '#25060F',
  'ink-2': '#6E3F4C',
  s1: '#FFFFFF',
  s2: '#FFDCDF',
  line: '#F3CBD0',
  edge: '#A06474',
  off: '#F0CDD2',
  'off-cote': '#D3A4AC',
  'off-ink': '#5E2F3C',
  accent: '#FF7A1A',
  'accent-press': '#FF934A',
  'on-accent': '#25060F',
  'accent-soft': '#EAF7A6',
  'on-accent-soft': '#4A5B00',
  danger: '#B5102C',
  'danger-soft': '#FFDDE1',
  'on-danger': '#FFFFFF',
  success: '#4A5B00',
  'success-soft': '#EAF7A6',
  warning: '#8A5300',
  'warning-soft': '#FAEFD9',
  dot: '#F2C4CA',
  scrim: 'rgba(17, 17, 20, .36)',
  'glass-bg': 'rgba(255, 255, 255, .84)',
  'glass-edge': 'rgba(37, 6, 15, .08)',
  'glass-opaque': '#FFFFFF',
  'shadow-float': '0 16px 40px -14px rgba(74, 12, 30, .3)',
} as const;

/** Colours of the dark theme: same names as the light one. */
export const dark = {
  ground: '#2B0613',
  ink: '#FFF7F2',
  'ink-2': '#CDADB7',
  s1: '#3D0E1E',
  s2: '#561D30',
  line: '#5A2336',
  edge: '#AE7F90',
  off: '#50283A',
  'off-cote': '#35131F',
  'off-ink': '#DCC3CB',
  accent: '#FF7A1A',
  'accent-press': '#FF934A',
  'on-accent': '#25060F',
  'accent-soft': '#3A4210',
  'on-accent-soft': '#D2F045',
  danger: '#FF8C99',
  'danger-soft': '#6B0F22',
  'on-danger': '#0B0B0D',
  success: '#D2F045',
  'success-soft': '#3A4210',
  warning: '#F2B84B',
  'warning-soft': '#33280F',
  dot: '#4A1426',
  scrim: 'rgba(0, 0, 0, .6)',
  'glass-bg': 'rgba(64, 16, 32, .84)',
  'glass-edge': 'rgba(255, 247, 242, .14)',
  'glass-opaque': '#401020',
  'shadow-float': '0 16px 40px -12px rgba(10, 0, 4, .7)',
} as const;

/** Spacing scale, in pixels at the default font size. */
export const space = {
  '1': 4,
  '2': 8,
  '3': 12,
  '4': 16,
  '5': 24,
  '6': 32,
  '7': 48,
  '8': 64,
  '9': 96,
} as const;

/** Corner radii, in pixels. */
export const radius = {
  chip: 9,
  field: 14,
  card: 22,
  panel: 30,
  block: 38,
  full: 999,
} as const;

/** Font stacks. */
export const font = {
  poster: '"AREA Poster", "Anybody", "Arial Narrow", sans-serif',
  web: '"Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
  ios: '-apple-system, "SF Pro Text", "Inter", sans-serif',
  android: '"Roboto", sans-serif',
} as const;

/** Text styles. `size` is in pixels at the default font size; the font is `font.web`. */
export const type = {
  body: { weight: 400, size: 16, lineHeight: 1.5 },
  'body-strong': { weight: 600, size: 16, lineHeight: 1.4 },
  label: { weight: 500, size: 15, lineHeight: 1.35 },
  caption: { weight: 500, size: 13, lineHeight: 1.4 },
  'title-2': { weight: 600, size: 28, lineHeight: 1.2 },
  'title-3': { weight: 600, size: 20, lineHeight: 1.3 },
} as const;

/**
 * Poster titles. `css` is the web value, `size` the largest size in pixels for the other clients.
 */
export const posterSize = {
  hero: { css: 'min(9.5rem, 20vw)', size: 152 },
  page: { css: 'min(6rem, 12vw)', size: 96 },
  admin: { css: 'min(4.6rem, 8vw)', size: 73.6 },
  section: { css: '2.4rem', size: 38.4 },
  card: { css: '2.2rem', size: 35.2 },
} as const;

/** Style shared by the poster titles. */
export const posterStyle = {
  weight: 900,
  stretch: '64%',
  leading: 0.84,
  tracking: '-.022em',
} as const;

/** Durations, in milliseconds. */
export const duration = {
  'dur-press': 120,
  'dur-hover': 180,
  'dur-state': 280,
  'dur-sheet': 420,
  'dur-goutte': 620,
  'dur-ressort': 900,
  'm-1': 140,
  'm-2': 260,
  'm-3': 460,
  'm-4': 720,
  'm-pas': 45,
} as const;

/** Durations when the user asks for reduced motion. */
export const reducedDuration = {
  'dur-press': 1,
  'dur-hover': 1,
  'dur-state': 1,
  'dur-sheet': 1,
  'dur-goutte': 1,
  'dur-ressort': 1,
  'm-1': 1,
  'm-2': 1,
  'm-3': 1,
  'm-4': 1,
  'm-pas': 0,
} as const;

/** Easing curves. */
export const easing = {
  'ease-standard': 'cubic-bezier(.2, 0, 0, 1)',
  'ease-exit': 'cubic-bezier(.4, 0, 1, 1)',
  'ease-spring': 'cubic-bezier(.34, 1.56, .64, 1)',
  'ease-bounce': 'cubic-bezier(.3, 1.7, .5, 1)',
  'm-sortie': 'cubic-bezier(.16, 1, .3, 1)',
  ressort:
    'linear(0, 0.069, 0.239, 0.456, 0.677, 0.873, 1.026, 1.128, 1.182, 1.196, 1.18, 1.146, 1.103, 1.059, 1.022, 0.993, 0.973, 0.964, 0.962, 0.965, 0.972, 0.981, 0.989, 0.996, 1.002, 1.005, 1.007, 1.008, 1.007, 1.005, 1.004, 1.002, 1.001, 1, 1)',
  'ressort-doux':
    'linear(0, 0.03, 0.106, 0.21, 0.326, 0.445, 0.56, 0.664, 0.755, 0.833, 0.896, 0.945, 0.983, 1.01, 1.028, 1.039, 1.045, 1.046, 1.044, 1.04, 1.036, 1.03, 1.025, 1.019, 1.015, 1.011, 1.007, 1.004, 1.002, 1.001, 0.999, 0.999, 0.998, 0.998, 1)',
  'm-ressort':
    'linear(0, 0.006, 0.025 2.8%, 0.101 6.1%, 0.539 18.9%, 0.721 25.3%, 0.849 31.5%, 0.937 38.1%, 0.968 41.8%, 0.991 45.7%, 1.006 50.1%, 1.015 55%, 1.017 63.9%, 1.001 85.9%, 1)',
  'm-ressort-vif':
    'linear(0, 0.012, 0.05 3%, 0.211 7.2%, 0.876 20.2%, 1.064 26.5%, 1.112 30.1%, 1.115 33.3%, 1.073 39.4%, 0.996 50.7%, 0.984 56.7%, 0.995 72.7%, 1.001 86%, 1)',
} as const;

/** Backdrop blur radii, in pixels. */
export const blur = {
  bar: 24,
  sheet: 40,
} as const;

/** Heights of controls, in pixels: the smallest pointer target and the main call to action. */
export const size = {
  target: 44,
  cta: 60,
} as const;

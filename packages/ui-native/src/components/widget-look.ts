import { palette } from '@area/ui-tokens';
import { createContext, useContext } from 'react';
import { type Tone, tones, useTheme } from '../theme';

/*
 * What the system does to the colours of a home screen widget: iOS can draw every widget in one
 * tint over dark glass, Android 12 and later can take the colours of the wallpaper. Without either,
 * the widgets keep the syrups of the design. Not part of the public API, except the type.
 */

/** How the system colours the widgets. Without it, the colours of the design. */
export type WidgetColours = 'tinted' | 'dynamic';

export const WidgetColoursContext = createContext<WidgetColours | undefined>(undefined);

/** A ground and the writing on it. */
export interface Pair {
  ground: string;
  ink: string;
}

export interface WidgetLook {
  surface: string;
  soft: string;
  ink: string;
  ink2: string;
  line: string;
  /** A widget painted in a syrup. */
  syrup: (tone: Exclude<Tone, 'off'>) => Pair;
  alert: Pair;
  /** The switch turned on. */
  on: { track: string; knob: string; mark: string };
  button: Pair;
  chips: Record<'ok' | 'warn' | 'bad' | 'neutral' | 'ink', Pair>;
}

const tint = '#BFD4FF';
const glass = 'rgba(191, 212, 255, 0.14)';
const bare: Pair = { ground: glass, ink: tint };

const tinted: WidgetLook = {
  surface: '#151E33',
  soft: glass,
  ink: tint,
  ink2: tint,
  line: 'rgba(191, 212, 255, 0.22)',
  syrup: () => ({ ground: '#151E33', ink: tint }),
  alert: bare,
  on: { track: tint, knob: '#3D4C6E', mark: tint },
  button: { ground: tint, ink: '#10182B' },
  chips: { ok: bare, warn: bare, bad: bare, neutral: bare, ink: bare },
};

/** Sample of the dynamic colours of a green wallpaper: the roles stay, the hues follow. */
const dynamic = {
  light: {
    surface: '#EEF2E4',
    soft: '#E1E6D5',
    ink: '#1A1C16',
    ink2: '#44483D',
    line: '#C5C8BA',
    primary: { ground: '#BCEBE6', ink: '#00201E' },
    error: { ground: '#FFDAD6', ink: '#410002' },
    good: { ground: '#D5EDB0', ink: '#141F00' },
    strong: { ground: '#410002', ink: '#FFDAD6' },
  },
  dark: {
    surface: '#1E201A',
    soft: '#33362D',
    ink: '#E3E3DA',
    ink2: '#C5C8BA',
    line: '#44483D',
    primary: { ground: '#1F4E4B', ink: '#BCEBE6' },
    error: { ground: '#93000A', ink: '#FFDAD6' },
    good: { ground: '#3A4D10', ink: '#D5EDB0' },
    strong: { ground: '#FFDAD6', ink: '#410002' },
  },
} as const;

export function useWidgetLook(): WidgetLook {
  const colours = useContext(WidgetColoursContext);
  const { colors, scheme } = useTheme();
  if (colours === 'tinted') return tinted;
  if (colours === 'dynamic') {
    const { primary, error, good, strong, ...base } = dynamic[scheme];
    const neutral = { ground: base.soft, ink: base.ink };
    return {
      ...base,
      syrup: (tone) => (tone === 'grenadine' ? error : primary),
      alert: error,
      on: { track: primary.ink, knob: primary.ground, mark: primary.ink },
      button: strong,
      chips: { ok: good, warn: neutral, bad: error, neutral, ink: strong },
    };
  }
  const { cassis, orgeat, pistache, grenadine } = palette;
  const good = { ground: pistache, ink: cassis };
  return {
    surface: colors.s1,
    soft: colors.s2,
    ink: colors.ink,
    ink2: colors.ink2,
    line: colors.line,
    syrup: (tone) => ({ ground: tones[tone].tone, ink: tones[tone].ink }),
    alert: { ground: grenadine, ink: cassis },
    on: { track: cassis, knob: pistache, mark: cassis },
    button: { ground: cassis, ink: orgeat },
    chips: {
      ok: good,
      warn: { ground: orgeat, ink: cassis },
      bad: { ground: grenadine, ink: cassis },
      neutral: { ground: colors.s2, ink: colors.ink },
      ink: { ground: cassis, ink: orgeat },
    },
  };
}

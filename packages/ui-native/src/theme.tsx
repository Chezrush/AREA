import { font, palette, posterStyle, theme, type } from '@area/ui-tokens';
import { createContext, type ReactNode, useContext, useEffect, useState } from 'react';
import { AccessibilityInfo, Platform, type TextStyle, useColorScheme, View } from 'react-native';

/** Light or dark. */
export type Scheme = 'light' | 'dark';

/** The colours of one theme. */
export type Colors = { readonly [Name in keyof (typeof theme)['light']]: string };

/** What every component reads. */
export interface AreaTheme {
  scheme: Scheme;
  colors: Colors;
  /** The person asked the system for less motion: nothing moves. */
  isMotionReduced: boolean;
}

const ThemeContext = createContext<AreaTheme>({
  scheme: 'light',
  colors: theme.light,
  isMotionReduced: false,
});

/** Props of {@link ThemeProvider}. */
export interface ThemeProviderProps {
  /** Follows the system when not set. */
  scheme?: Scheme;
  /** Forces reduced motion on or off. Follows the system when not set. */
  isMotionReduced?: boolean;
  children: ReactNode;
}

/** Gives the theme to the components and paints the ground behind them. */
export function ThemeProvider({ scheme, isMotionReduced: forced, children }: ThemeProviderProps) {
  const system = useColorScheme();
  const active: Scheme = scheme ?? (system === 'dark' ? 'dark' : 'light');
  const [systemReduced, setMotionReduced] = useState(false);
  const isMotionReduced = forced ?? systemReduced;
  useEffect(() => {
    let isMounted = true;
    void AccessibilityInfo.isReduceMotionEnabled().then((value) => {
      if (isMounted) setMotionReduced(value);
    });
    const subscription = AccessibilityInfo.addEventListener(
      'reduceMotionChanged',
      setMotionReduced,
    );
    return () => {
      isMounted = false;
      subscription.remove();
    };
  }, []);
  const colors = theme[active];
  return (
    <ThemeContext.Provider value={{ scheme: active, colors, isMotionReduced }}>
      <View style={{ flex: 1, backgroundColor: colors.ground }}>{children}</View>
    </ThemeContext.Provider>
  );
}

/** The theme of the nearest {@link ThemeProvider}. */
export function useTheme(): AreaTheme {
  return useContext(ThemeContext);
}

/** The syrups: the colour, the darker side that gives it depth, and the text written on it. */
export const tones = {
  mandarine: { tone: palette.mandarine, side: palette.mandarineCote, ink: palette.cassis },
  curacao: { tone: palette.curacao, side: palette.curacaoCote, ink: palette.cassis },
  litchi: { tone: palette.litchi, side: palette.litchiCote, ink: palette.cassis },
  pistache: { tone: palette.pistache, side: palette.pistacheCote, ink: palette.cassis },
  grenadine: { tone: palette.grenadine, side: palette.grenadineCote, ink: palette.cassis },
  orgeat: { tone: palette.orgeat, side: palette.orgeatCote, ink: palette.cassis },
  cassis: { tone: palette.cassis, side: palette.cassisCote, ink: palette.orgeat },
} as const;

/** The colours a service or an AREA can have; `off` is waiting, paused or unknown. */
export type Tone = keyof typeof tones | 'off';

/** The three colours of a tone. `off` follows the theme. */
export function useTone(tone: Tone): { tone: string; side: string; ink: string } {
  const { colors } = useTheme();
  return tone === 'off'
    ? { tone: colors.off, side: colors.offCote, ink: colors.offInk }
    : tones[tone];
}

// The system font of each platform; React Native uses it when no family is set.
const systemFont = Platform.select<TextStyle>({
  web: { fontFamily: font.web },
  default: {},
});

const style = (name: keyof typeof type): TextStyle => ({
  ...systemFont,
  fontSize: type[name].size,
  lineHeight: Math.round(type[name].size * type[name].lineHeight),
  fontWeight: `${type[name].weight}`,
});

/** Text styles, without a colour. They follow the text size of the system. */
export const text = {
  body: style('body'),
  bodyStrong: style('bodyStrong'),
  label: style('label'),
  caption: style('caption'),
  title2: style('title2'),
  title3: style('title3'),
} as const;

/**
 * A poster title of `size` density-independent pixels. The app loads
 * `fonts/AREAPoster-Black.ttf` under the name `AREAPoster-Black`.
 */
export function poster(size: number): TextStyle {
  // Lines this tight are shorter than the letters: without room of their own, iOS cuts the accents
  // of the first line and the descenders of the last. The margins take that room back, so the
  // title sits where its lines alone would put it.
  const above = Math.ceil(size * 0.28);
  const below = Math.ceil(size * 0.12);
  return {
    fontFamily: 'AREAPoster-Black',
    fontSize: size,
    lineHeight: Math.round(size * 0.84),
    paddingTop: above,
    marginTop: -above,
    paddingBottom: below,
    marginBottom: -below,
    letterSpacing: size * Number.parseFloat(posterStyle.tracking),
    textTransform: 'none',
  };
}

/** The smallest touch target: 48 dp on Android, 44 pt elsewhere. */
export const touchTarget = Platform.OS === 'android' ? 48 : 44;

// AREA UI · thème Tailwind (web) et NativeWind (mobile). Les couleurs lisent les variables de tokens.css.
import type { Config } from 'tailwindcss';
import { sirop, space, radius, font } from './tokens';

const cssVar = (name: string) => `var(--${name})`;

export default {
  content: ['./src/**/*.{ts,tsx}', './app/**/*.{ts,tsx}'],
  darkMode: ['variant', ['&:where([data-theme="dark"], [data-theme="dark"] *)', '@media (prefers-color-scheme: dark) { &:where(:not([data-theme="light"], [data-theme="light"] *)) }']],
  theme: {
    extend: {
      colors: {
        ...sirop,
        'ground': cssVar('ground'),
        'ink': cssVar('ink'),
        'ink-2': cssVar('ink-2'),
        's1': cssVar('s1'),
        's2': cssVar('s2'),
        'line': cssVar('line'),
        'edge': cssVar('edge'),
        'off': cssVar('off'),
        'off-cote': cssVar('off-cote'),
        'off-ink': cssVar('off-ink'),
        'accent': cssVar('color-accent'),
        'accent-press': cssVar('color-accent-press'),
        'on-accent': cssVar('color-on-accent'),
        'accent-soft': cssVar('color-accent-soft'),
        'on-accent-soft': cssVar('color-on-accent-soft'),
        'danger': cssVar('color-danger'),
        'danger-soft': cssVar('color-danger-soft'),
        'on-danger': cssVar('color-on-danger'),
        'success': cssVar('color-success'),
        'success-soft': cssVar('color-success-soft'),
        'warning': cssVar('color-warning'),
        'warning-soft': cssVar('color-warning-soft'),
        'dot': cssVar('color-dot'),
        scrim: cssVar('color-scrim'), glass: cssVar('glass-bg'),
      },
      fontFamily: { poster: [font.poster], web: [font.web], ios: [font.ios], android: [font.android] },
      spacing: Object.fromEntries(Object.entries(space).map(([k, v]) => [k, `${v}px`])),
      borderRadius: Object.fromEntries(Object.entries(radius).map(([k, v]) => [k, `${v}px`])),
      boxShadow: { float: cssVar('shadow-float') },
      backdropBlur: { bar: '24px', sheet: '40px' },
      transitionTimingFunction: { standard: cssVar('ease-standard'), sortie: cssVar('m-sortie'), ressort: cssVar('m-ressort'), 'ressort-vif': cssVar('m-ressort-vif') },
      transitionDuration: { press: '140ms', state: '260ms', enter: '460ms', page: '720ms' },
    },
  },
} satisfies Config;

// NativeWind : même preset, et les variables par thème avec vars().
// import { vars } from 'nativewind'; import { theme } from './tokens';
// export const lightVars = vars(Object.fromEntries(Object.entries(theme.light).map(([k, v]) => [`--${k}`, v])));
// export const darkVars = vars(Object.fromEntries(Object.entries(theme.dark).map(([k, v]) => [`--${k}`, v])));
// <View style={colorScheme === "dark" ? darkVars : lightVars}> … </View>

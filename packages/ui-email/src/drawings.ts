import { palette, theme } from '@area/ui-tokens';
import type { IconName } from './components/icons.ts';

// Names and colours of the drawings, shared by the emails and by the script that renders them.

/** What an email is about: the colour of the drop in its head. The title says it in words. */
export type Tone = 'alert' | 'action' | 'info' | 'done';

export const tones: Record<Tone, { drop: string; edge: string }> = {
  alert: { drop: palette.grenadine, edge: palette.grenadineCote },
  action: { drop: palette.mandarine, edge: palette.mandarineCote },
  info: { drop: palette.curacao, edge: palette.curacaoCote },
  done: { drop: palette.pistache, edge: palette.pistacheCote },
};

export const iconColors = {
  ink: theme.light.ink,
  'ink-dark': theme.dark.ink,
  ink2: theme.light.ink2,
  'ink2-dark': theme.dark.ink2,
  'on-accent': theme.light.onAccent,
  cassis: palette.cassis,
} as const;

export type IconColor = keyof typeof iconColors;

/** Paths under the brand/ folder of the web client. */
export const iconFile = (name: IconName, color: IconColor) => `mail/icon-${name}-${color}.png`;
export const dropFile = (tone: Tone, name: IconName) => `mail/drop-${tone}-${name}.png`;
export const POSTER_FONT_FILE = 'poster.ttf';

// Every file the emails load from the brand/ folder of the web client. The PNG images are drawn
// from the icon paths when asked for: Gmail and Outlook drop inline SVG.
import { readFile } from 'node:fs/promises';
import { palette } from '@area/ui-tokens';
import sharp from 'sharp';
import { type IconName, icons } from '../src/components/icons.ts';
import {
  dropFile,
  type IconColor,
  iconColors,
  iconFile,
  POSTER_FONT_FILE,
  type Tone,
  tones,
} from '../src/drawings.ts';

export interface BrandAsset {
  /** Path under brand/. */
  name: string;
  source: Buffer;
}

// Twice the displayed size, for high density screens.
const SCALE = 2;

const stroke = (name: IconName, color: string) =>
  `<path d="${icons[name]}" fill="none" stroke="${color}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>`;

const png = (width: number, height: number, body: string) =>
  sharp(
    Buffer.from(
      `<svg xmlns="http://www.w3.org/2000/svg" width="${width * SCALE}" height="${height * SCALE}" viewBox="0 0 ${width} ${height}">${body}</svg>`,
    ),
  )
    .png({ palette: true })
    .toBuffer();

// The 40px drop, its 2px edge, its highlight and its icon (18px, at 11,11).
const drop = (tone: Tone, name: IconName) =>
  png(
    40,
    42,
    `<circle cx="20" cy="22" r="20" fill="${tones[tone].edge}"/>` +
      `<circle cx="20" cy="20" r="20" fill="${tones[tone].drop}"/>` +
      '<path d="M5.7 16.9A14.6 14.6 0 0 1 12.6 7.4" fill="none" stroke="#fff" stroke-opacity="0.72" stroke-width="2" stroke-linecap="round"/>' +
      `<g transform="translate(11 11) scale(0.75)">${stroke(name, palette.cassis)}</g>`,
  );

export async function brandAssets(): Promise<BrandAsset[]> {
  const file = async (name: string, path: string) => ({
    name,
    source: await readFile(new URL(path, import.meta.url)),
  });
  const names = Object.keys(icons) as IconName[];
  return Promise.all([
    ...['area-ink.png', 'area-orgeat.png'].map((logo) =>
      file(logo, `../../ui-tokens/logos/png/${logo}`),
    ),
    file(POSTER_FONT_FILE, '../../ui-native/fonts/AREAPoster-Black.ttf'),
    ...names.flatMap((name) => [
      ...(Object.keys(iconColors) as IconColor[]).map(async (color) => ({
        name: iconFile(name, color),
        source: await png(
          18,
          18,
          `<g transform="scale(0.75)">${stroke(name, iconColors[color])}</g>`,
        ),
      })),
      ...(Object.keys(tones) as Tone[]).map(async (tone) => ({
        name: dropFile(tone, name),
        source: await drop(tone, name),
      })),
    ]),
  ]);
}

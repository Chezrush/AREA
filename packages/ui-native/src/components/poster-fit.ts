import { posterStyle } from '@area/ui-tokens';

/**
 * Widths of the letters of the poster face, in ems. The font ships with the app, so a title can be
 * sized before it is drawn: React Native cannot measure text ahead, and a browser would cut a long
 * word in two.
 */
const groups: readonly (readonly [string, number])[] = [
  ['ilI', 0.23],
  ['j.,:!', 0.24],
  ["'’ ", 0.16],
  ['-', 0.31],
  ['ftzEFLZ', 0.36],
  ['17T', 0.42],
  ['€', 0.51],
  ['%&', 0.59],
  ['N', 0.59],
  ['Œ«»', 0.61],
  ['Æ#@', 0.66],
  ['…', 0.69],
  ['mM', 0.72],
  ['œæ', 0.73],
  ['wW', 0.75],
];

function letterWidth(letter: string) {
  return groups.find(([letters]) => letters.includes(letter))?.[1] ?? 0.48;
}

/**
 * The largest size, at most `size`, at which the longest word holds in `width`, once the system has
 * enlarged the text by `scale`.
 */
export function posterFit(title: string, size: number, width: number, scale = 1) {
  const tracking = Number.parseFloat(posterStyle.tracking);
  const ems = title
    .split(/\s+/)
    .map((word) => [...word].reduce((sum, letter) => sum + letterWidth(letter) + tracking, 0));
  return Math.min(size, width / scale / Math.max(...ems, 1));
}

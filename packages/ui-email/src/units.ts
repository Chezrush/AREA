import { type Lang, number, plural } from './lang.ts';
import { locales, type Messages } from './locales/index.ts';
import { fill } from './text.tsx';

/** Writes a count with its unit, in the right number: "1 hour", "0 minute", "312 runs". */
export function amount(lang: Lang, unit: keyof Messages['common']['units'], count: number): string {
  return fill(plural(lang, count, locales[lang].common.units[unit]), {
    count: number(lang, count),
  });
}

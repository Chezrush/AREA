import type { Lang } from './lang.ts';
import { locales } from './locales/index.ts';
import type { SessionFacts } from './mail.tsx';
import { fill } from './text.tsx';

/** The rows of the data box that says where and when an account was used. */
export function sessionRows(lang: Lang, { when, device, ip, place }: SessionFacts) {
  const text = locales[lang].common;
  return [
    { label: text.when, value: when },
    { label: text.device, value: device },
    { label: text.ip, value: ip },
    { label: text.place, value: fill(text.approximate, { place }) },
  ];
}

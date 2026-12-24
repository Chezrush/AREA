/** Languages the emails are written in. */
export type Lang = 'en' | 'fr';

/** Picks the language of an account from its BCP 47 tag; English when it is unknown. */
export function toLang(locale: string): Lang {
  return locale.toLowerCase().split('-')[0] === 'fr' ? 'fr' : 'en';
}

/** The forms of a counted string; `zero`, when given, replaces the rule of the language at 0. */
export interface Forms {
  zero?: string;
  one: string;
  other: string;
}

/** Picks the form of a count. */
export function plural(lang: Lang, count: number, forms: Forms): string {
  if (count === 0 && forms.zero !== undefined) return forms.zero;
  return new Intl.PluralRules(lang).select(count) === 'one' ? forms.one : forms.other;
}

/** A value that opens a sentence: "lundi" becomes "Lundi". */
export function sentenceStart(lang: Lang, value: string): string {
  return value.charAt(0).toLocaleUpperCase(lang) + value.slice(1);
}

/** Writes a list of names the way the language does: "A, B and C". */
export function list(lang: Lang, items: readonly string[]): string {
  return new Intl.ListFormat(lang === 'en' ? 'en-GB' : 'fr').format(items);
}

/** Writes a number the way the language does. */
export function number(lang: Lang, value: number, options?: Intl.NumberFormatOptions): string {
  return new Intl.NumberFormat(lang, options).format(value);
}

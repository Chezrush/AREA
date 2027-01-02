/**
 * Address of a public page in a language: `/fr/…` in French, without a prefix in English. It is apart
 * from `site.ts`, whose texts the application does not load.
 *
 * @param path - Address in English, without the final slash: '' is the home page.
 */
export function pathOf(path: string, language: string | undefined): string {
  return `${language === 'fr' ? '/fr' : ''}${path}` || '/';
}

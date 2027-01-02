import type { Language } from '@/i18n/i18n';
import { dataOf } from './data';
import { LANGUAGES, ORIGIN, type SitePage, urlOf } from './site';

const LOCALES: Record<Language, string> = { en: 'en_US', fr: 'fr_FR' };

const escapeHtml = (text: string) =>
  text
    .replaceAll('&', '&amp;')
    .replaceAll('"', '&quot;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;');

/** Structured data in a script element, which no text may close. */
const dataScript = (data: object) =>
  `<script type="application/ld+json">${JSON.stringify(data).replaceAll('<', '\\u003c')}</script>`;

/**
 * The HTML document of a public page, readable by those that run no script: search engines, the
 * crawlers of AI assistants and messengers.
 *
 * @param links - Elements that load the stylesheet and the fonts.
 * @param body - HTML of the page.
 */
export function documentOf(
  page: SitePage,
  language: Language,
  links: string,
  body: string,
): string {
  const url = urlOf(page, language);
  const title = page.title[language];
  const description = page.description[language];
  const meta = (key: 'name' | 'property', name: string, content: string) =>
    `<meta ${key}="${name}" content="${escapeHtml(content)}">`;
  const alternate = (hreflang: string, to: Language) =>
    `<link rel="alternate" hreflang="${hreflang}" href="${urlOf(page, to)}">`;

  const head = [
    '<meta charset="UTF-8">',
    '<meta name="viewport" content="width=device-width, initial-scale=1">',
    `<title>${escapeHtml(title)}</title>`,
    meta('name', 'description', description),
    // Lets search engines show the whole description and the large image.
    meta('name', 'robots', 'max-snippet:-1, max-image-preview:large'),
    `<link rel="canonical" href="${url}">`,
    ...LANGUAGES.map((other) => alternate(other, other)),
    alternate('x-default', LANGUAGES[0]),
    meta('property', 'og:type', 'website'),
    meta('property', 'og:site_name', 'AREA'),
    meta('property', 'og:title', title),
    meta('property', 'og:description', description),
    meta('property', 'og:url', url),
    meta('property', 'og:image', `${ORIGIN}${page.image}?lang=${language}`),
    meta('property', 'og:image:type', 'image/png'),
    meta('property', 'og:image:width', '1200'),
    meta('property', 'og:image:height', '630'),
    meta('property', 'og:image:alt', page.imageAlt[language]),
    meta('property', 'og:locale', LOCALES[language]),
    ...LANGUAGES.filter((other) => other !== language).map((other) =>
      meta('property', 'og:locale:alternate', LOCALES[other]),
    ),
    meta('name', 'twitter:card', 'summary_large_image'),
    meta('name', 'theme-color', '#FF7A1A'),
    '<link rel="icon" href="/favicon.ico" sizes="48x48">',
    '<link rel="icon" href="/favicon.svg" type="image/svg+xml">',
    '<link rel="apple-touch-icon" href="/apple-touch-icon.png">',
    '<link rel="manifest" href="/site.webmanifest">',
    links,
    dataScript(dataOf(page, language)),
  ];
  return `<!doctype html>\n<html lang="${language}">\n<head>\n${head.join('\n')}\n</head>\n<body>${body}</body>\n</html>\n`;
}

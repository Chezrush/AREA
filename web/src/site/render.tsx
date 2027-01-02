import { renderToStaticMarkup } from 'react-dom/server';
import { documentOf } from './document';
import { home } from './home';
import { pathOf } from './paths';
import { LANGUAGES, ORIGIN, type SitePage, texts, urlOf } from './site';

/** Every public page. A page added here gets its addresses, its tags and its place in the sitemap. */
export const pages: SitePage[] = [home];

/** Crawlers are welcome, the ones of AI assistants included. The API has nothing to read. */
const robots = `User-agent: *
Disallow: /api/

Sitemap: ${ORIGIN}/sitemap.xml
`;

/** The sitemap, where each address names the same page in the other languages. */
function sitemap(): string {
  const urls = pages.flatMap((page) => {
    const lastmod = page.updatedAt ? `    <lastmod>${page.updatedAt}</lastmod>\n` : '';
    const alternates = [
      ...LANGUAGES.map((to) => [to, to] as const),
      ['x-default', LANGUAGES[0]] as const,
    ]
      .map(
        ([hreflang, to]) =>
          `    <xhtml:link rel="alternate" hreflang="${hreflang}" href="${urlOf(page, to)}"/>\n`,
      )
      .join('');
    return LANGUAGES.map(
      (language) => `  <url>
    <loc>${urlOf(page, language)}</loc>
${lastmod}${alternates}    <image:image><image:loc>${ORIGIN}${page.image}?lang=${language}</image:loc></image:image>
  </url>
`,
    );
  });
  return `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
${urls.join('')}</urlset>
`;
}

/** A summary of the site for language models (llmstxt.org). */
function llms(): string {
  const list = LANGUAGES.map(
    (language) =>
      `## ${texts[language].languageName}\n\n${pages
        .map((p) => `- [${p.title[language]}](${urlOf(p, language)}): ${p.description[language]}`)
        .join('\n')}\n`,
  );
  return `# AREA\n\n> ${texts.en.home.description}\n\n${texts.en.home.intro}\n\n${list.join('\n')}
## Optional

- [Every page in full](${ORIGIN}/llms-full.txt): the same pages as one text.
`;
}

/** Every page as one text, for the assistants that read a single file. */
function llmsFull(): string {
  const content = LANGUAGES.flatMap((language) =>
    pages.map(
      (page) =>
        `## ${page.title[language]}\n\n${urlOf(page, language)}\n\n${page.markdown(language)}\n`,
    ),
  );
  return `# AREA\n\n> ${texts.en.home.description}\n\n${content.join('\n')}`;
}

/** File that holds a public address: `/fr` is `pages/fr.html`, and `/` is `pages/index.html`. */
const fileOf = (path: string) => `pages/${path === '/' ? 'index' : path.slice(1)}.html`;

/**
 * Renders the public site.
 *
 * @param links - Elements that load the stylesheet and the fonts, which the build names.
 * @returns The content of each file, by its path under `dist/site/`.
 */
export function renderSite(links: string): Record<string, string> {
  const files: Record<string, string> = {
    'robots.txt': robots,
    'sitemap.xml': sitemap(),
    'llms.txt': llms(),
    'llms-full.txt': llmsFull(),
  };
  for (const page of pages) {
    for (const language of LANGUAGES) {
      const body = renderToStaticMarkup(<page.Body language={language} />)
        // Without a script nothing sets the states that React Aria gives to its elements: without this
        // mark, the styles read the ones of the browser (hover, focus).
        .replaceAll(' data-rac=""', '');
      files[fileOf(pathOf(page.path, language))] = documentOf(page, language, links, body);
    }
  }
  return files;
}

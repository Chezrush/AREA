import { describe, expect, it } from 'vitest';
import { documentOf } from './document';
import { home } from './home';
import { pathOf } from './paths';
import { pages, renderSite } from './render';
import { LANGUAGES, ORIGIN, type SitePage, urlOf } from './site';

const files = renderSite('<link rel="stylesheet" href="/s.css">');
const parse = (html: string | undefined) =>
  new DOMParser().parseFromString(html ?? '', 'text/html');
const fileOf = (page: SitePage, language: 'en' | 'fr') =>
  `pages/${pathOf(page.path, language).slice(1) || 'index'}.html`;
const cases = pages.flatMap((page) => LANGUAGES.map((language) => ({ page, language })));

describe.each(cases)('the page "$page.path" in $language', ({ page, language }) => {
  const document = parse(files[fileOf(page, language)]);
  const content = (selector: string) => document.querySelector(selector)?.getAttribute('content');

  it('has its text in the HTML, under one title', () => {
    expect(document.documentElement.lang).toBe(language);
    expect(document.querySelectorAll('h1')).toHaveLength(1);
    expect(document.querySelector('main p')?.textContent).toMatch(/\w{3}/);
  });

  it('has a title and a description that a search engine shows whole', () => {
    expect(document.title.length).toBeLessThanOrEqual(60);
    expect(document.title).toContain('AREA');
    const description = content('meta[name="description"]') ?? '';
    expect(description.length).toBeGreaterThan(70);
    expect(description.length).toBeLessThanOrEqual(160);
  });

  it('is its own canonical address and links every language', () => {
    expect(document.querySelector('link[rel="canonical"]')?.getAttribute('href')).toBe(
      urlOf(page, language),
    );
    const alternates = [...document.querySelectorAll('link[rel="alternate"]')].map((link) => [
      link.getAttribute('hreflang'),
      link.getAttribute('href'),
    ]);
    expect(alternates).toEqual([
      ['en', urlOf(page, 'en')],
      ['fr', urlOf(page, 'fr')],
      ['x-default', urlOf(page, 'en')],
    ]);
  });

  it('gives messengers a title, a text and an image in its language', () => {
    expect(content('meta[property="og:url"]')).toBe(urlOf(page, language));
    expect(content('meta[property="og:title"]')).toBe(page.title[language]);
    expect(content('meta[property="og:image"]')).toBe(`${ORIGIN}${page.image}?lang=${language}`);
    expect(content('meta[property="og:image:alt"]')).toBe(page.imageAlt[language]);
    expect(content('meta[name="twitter:card"]')).toBe('summary_large_image');
  });

  it('runs no script, and its structured data is valid JSON', () => {
    const scripts = [...document.querySelectorAll('script')];
    expect(scripts.map((script) => script.type)).toEqual(['application/ld+json']);
    const data = JSON.parse(scripts[0]?.textContent ?? '');
    expect(data['@context']).toBe('https://schema.org');
    expect(data['@graph']).not.toHaveLength(0);
  });
});

it('lists every page in the sitemap and in llms.txt', () => {
  const sitemap = new DOMParser().parseFromString(files['sitemap.xml'] ?? '', 'text/xml');
  const addresses = cases.map(({ page, language }) => urlOf(page, language));
  expect([...sitemap.querySelectorAll('loc')].map((loc) => loc.textContent)).toEqual(addresses);
  for (const address of addresses) expect(files['llms.txt']).toContain(`](${address})`);
});

it('keeps crawlers out of the API only', () => {
  expect(files['robots.txt']?.match(/^Disallow:.*$/gm)).toEqual(['Disallow: /api/']);
});

it('writes a text as text, never as markup', () => {
  const text = '"><script>alert(1)</script>&';
  const both = { en: text, fr: text };
  const page = { ...home, title: both, description: both, data: () => [{ name: text }] };
  const document = parse(documentOf(page, 'en', '', ''));

  expect(document.title).toBe(text);
  expect(document.querySelector('meta[name="description"]')?.getAttribute('content')).toBe(text);
  expect(document.querySelectorAll('script')).toHaveLength(1);
});

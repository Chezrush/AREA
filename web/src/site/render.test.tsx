import { describe, expect, it } from 'vitest';
import { connectedServices, templates } from './catalogue';
import { documentOf } from './document';
import { home } from './home';
import { pathOf } from './paths';
import { pages, renderSite } from './render';
import { LANGUAGES, ORIGIN, type SitePage, texts, urlOf } from './site';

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

    // Every reference leads to a node of the page, or to the page in another language.
    const nodes: Record<string, unknown>[] = data['@graph'];
    const known = [...nodes.map((node) => node['@id']), ...LANGUAGES.map((l) => urlOf(page, l))];
    const references = JSON.stringify(nodes).matchAll(/\{"@id":"([^"]+)"\}/g);
    for (const [, reference] of references) expect(known).toContain(reference);
  });

  it('has no inline style, which the content security policy blocks', () => {
    expect(document.querySelectorAll('[style], style')).toHaveLength(0);
  });

  it('claims no rating and no review', () => {
    expect(document.querySelector('script')?.textContent).not.toMatch(
      /"(aggregateRating|review|reviewRating)"/,
    );
  });
});

it('lists every page in the sitemap and in llms.txt', () => {
  const sitemap = new DOMParser().parseFromString(files['sitemap.xml'] ?? '', 'text/xml');
  const addresses = cases.map(({ page, language }) => urlOf(page, language));
  expect([...sitemap.querySelectorAll('url > loc')].map((loc) => loc.textContent)).toEqual(
    addresses,
  );
  const images = cases.map(({ page, language }) => `${ORIGIN}${page.image}?lang=${language}`);
  expect([...sitemap.querySelectorAll('image > loc')].map((loc) => loc.textContent)).toEqual(
    images,
  );
  for (const address of addresses) expect(files['llms.txt']).toContain(`](${address})`);
});

describe.each(LANGUAGES)('the home page in %s', (language) => {
  const document = parse(files[fileOf(home, language)]);
  const text = document.querySelector('main')?.textContent ?? '';
  const data = JSON.parse(document.querySelector('script')?.textContent ?? '');
  const node = data['@graph'].find(
    (each: { '@id': string }) => each['@id'] === urlOf(home, language),
  );

  it('shows every question and answer of its structured data', () => {
    expect(node['@type']).toContain('FAQPage');
    expect(node.mainEntity).toHaveLength(texts[language].home.faq.items.length);
    for (const { name, acceptedAnswer } of node.mainEntity) {
      expect(text).toContain(name);
      expect(text).toContain(acceptedAnswer.text);
    }
  });

  it('leads from its footer to the parts of the page, and to the pages of its language', () => {
    const links = [...document.querySelectorAll('footer nav a')].map(
      (link) => link.getAttribute('href') ?? '',
    );
    const home = pathOf('', language);
    const parts = links.filter((link) => link.startsWith(`${home}#`));
    expect(parts).toHaveLength(4);
    for (const part of parts) {
      expect(document.getElementById(part.slice(home.length + 1))).not.toBeNull();
    }
    for (const path of ['/terms', '/privacy', '/data-request', '/legal-notice', '/contact']) {
      expect(links).toContain(pathOf(path, language));
    }
    expect(new Set(links).size).toBe(links.length);
  });

  it('shows the services and the examples of its structured data', () => {
    const [services, examples] = node.mentions.map(
      ({ itemListElement }: { itemListElement: { name: string }[] }) =>
        itemListElement.map(({ name }) => name),
    );
    expect(services).toEqual(connectedServices.map(({ name }) => name[language]));
    expect(examples).toHaveLength(templates.size);
    for (const name of [...services, ...examples]) expect(text).toContain(name);
  });
});

it('runs the example with the message that its template proposes', () => {
  const text = parse(files['pages/index.html']).querySelector('.site-run')?.textContent;
  expect(text).toContain(templates.get('urgent-email')?.name.en);
  expect(text).toContain(
    `Urgent email from Léa <lea@example.com>: ${texts.en.home.demo.sampleSubject}`,
  );
  expect(text).not.toContain('{{');
});

it('keeps a French sign on the line of its word', () => {
  expect(JSON.stringify(texts.fr)).not.toMatch(/ [:;?!»]|« /);
});

it('describes on the home page every service of the server that needs an account', () => {
  const services = connectedServices.map(({ name }) => name.en);
  expect(services).toEqual(expect.arrayContaining(['Discord', 'GitHub', 'Google']));
  const main = parse(files['pages/index.html']).querySelector('main');
  const titles = [...(main?.querySelectorAll('h3') ?? [])].map((title) => title.textContent);
  expect(titles).toEqual(expect.arrayContaining(services));
  expect(titles).not.toContain('AI');
  expect(titles).not.toContain('Text');
  for (const { actions = [], reactions = [] } of connectedServices) {
    for (const { description } of [...actions, ...reactions]) {
      expect(main?.textContent).toContain(description.en);
      expect(files['llms-full.txt']).toContain(description.fr);
    }
  }
});

it('keeps crawlers out of the API only', () => {
  expect(files['robots.txt']?.match(/^Disallow:.*$/gm)).toEqual(['Disallow: /api/']);
});

it('writes a text as text, never as markup', () => {
  const text = '"><script>alert(1)</script>&';
  const both = { en: text, fr: text };
  const page = { ...home, title: both, description: both, data: () => ({ headline: text }) };
  const document = parse(documentOf(page, 'en', '', ''));

  expect(document.title).toBe(text);
  expect(document.querySelector('meta[name="description"]')?.getAttribute('content')).toBe(text);
  expect(document.querySelectorAll('script')).toHaveLength(1);
});

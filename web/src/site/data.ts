import type { Language } from '@/i18n/i18n';
import { LANGUAGES, ORIGIN, type SitePage, SOURCE_CODE, texts, urlOf } from './site';

/** A node of the structured data (schema.org). */
export type Data = Record<string, unknown>;

const APPLICATION = `${ORIGIN}/#application`;
const ANDROID = `${ORIGIN}/#android`;
const ORGANIZATION = `${ORIGIN}/#organization`;
const WEBSITE = `${ORIGIN}/#website`;

/** An ordered list, such as the steps or the examples of a page. */
export function itemList(name: string, items: Data[]): Data {
  return {
    '@type': 'ItemList',
    name,
    numberOfItems: items.length,
    itemListElement: items.map((item, index) => ({
      '@type': 'ListItem',
      position: index + 1,
      ...item,
    })),
  };
}

/**
 * The structured data of a page: who publishes it, the site, the two applications and the page, linked
 * by their identifiers so that a reader knows that every page speaks of the same product. It says nothing that the site does not show: a rating or a number of users would be made up.
 */
export function dataOf(page: SitePage, language: Language): Data {
  const t = texts[language];
  const url = urlOf(page, language);
  const free = { '@type': 'Offer', price: 0, priceCurrency: 'EUR' };
  const publisher = { '@id': ORGANIZATION };
  const image = {
    '@type': 'ImageObject',
    url: `${ORIGIN}${page.image}?lang=${language}`,
    width: 1200,
    height: 630,
    caption: page.imageAlt[language],
  };

  const graph: Data[] = [
    {
      '@type': 'Organization',
      '@id': ORGANIZATION,
      name: 'AREA',
      url: `${ORIGIN}/`,
      logo: { '@type': 'ImageObject', url: `${ORIGIN}/icon-512.png`, width: 512, height: 512 },
      sameAs: [SOURCE_CODE],
    },
    {
      '@type': 'WebSite',
      '@id': WEBSITE,
      name: 'AREA',
      url: `${ORIGIN}/`,
      inLanguage: LANGUAGES,
      publisher,
    },
    {
      '@type': 'WebApplication',
      '@id': APPLICATION,
      name: 'AREA',
      url: `${ORIGIN}/`,
      description: t.home.description,
      applicationCategory: 'UtilitiesApplication',
      operatingSystem: 'Any',
      browserRequirements: 'JavaScript',
      inLanguage: LANGUAGES,
      isAccessibleForFree: true,
      offers: free,
      publisher,
    },
    {
      '@type': 'MobileApplication',
      '@id': ANDROID,
      name: 'AREA',
      applicationCategory: 'UtilitiesApplication',
      operatingSystem: 'Android',
      downloadUrl: `${ORIGIN}/download/area.apk`,
      inLanguage: LANGUAGES,
      isAccessibleForFree: true,
      offers: free,
      publisher,
    },
    {
      '@type': 'WebPage',
      '@id': url,
      url,
      name: page.title[language],
      description: page.description[language],
      inLanguage: language,
      ...(page.updatedAt && { dateModified: page.updatedAt }),
      isPartOf: { '@id': WEBSITE },
      about: [{ '@id': APPLICATION }, { '@id': ANDROID }],
      publisher,
      image,
      // English is the language that the others are translated from.
      ...(language === LANGUAGES[0]
        ? { workTranslation: LANGUAGES.slice(1).map((other) => ({ '@id': urlOf(page, other) })) }
        : { translationOfWork: { '@id': urlOf(page, LANGUAGES[0]) } }),
      ...page.data(language),
    },
  ];
  return { '@context': 'https://schema.org', '@graph': graph };
}

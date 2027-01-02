import type { ComponentType } from 'react';
import type { Language } from '@/i18n/i18n';
import type { Data } from './data';
import en from './en.json';
import fr from './fr.json';
import { pathOf } from './paths';

/**
 * Stands for the origin of the site in the built files: one image serves every host, and
 * `nginx/site.sh` writes the real one when the container starts.
 */
export const ORIGIN = 'https://area.invalid';

/** Where anyone can read the code of AREA. */
export const SOURCE_CODE = 'https://github.com/Chezrush/AREA';

/** Languages of the public pages, the default one first. */
export const LANGUAGES = ['en', 'fr'] as const satisfies readonly Language[];

/** Texts of the public pages. They are apart from the ones of the application, which never loads them. */
export const texts: Record<Language, typeof en> = { en, fr };

/** A page that anyone can read, and that search engines index. */
export interface SitePage {
  /** Address in English, without the final slash: '' is the home page. */
  path: string;
  title: Record<Language, string>;
  /** Shown under the title by search engines: 160 characters at most. */
  description: Record<Language, string>;
  /** Address of the share image, drawn by the gateway (ADR 0029). */
  image: string;
  imageAlt: Record<Language, string>;
  /** Day of the last change of its content (2026-12-31), when the content itself says it. */
  updatedAt?: string;
  /** What this page adds to the node that describes it, see `dataOf`. */
  data: (language: Language) => Data;
  /** The content of the page for language models (`llms-full.txt`), under its title. */
  markdown: (language: Language) => string;
  Body: ComponentType<{ language: Language }>;
}

/** Address of a page with the origin, as canonical links, sitemaps and messengers need it. */
export function urlOf(page: Pick<SitePage, 'path'>, language: Language): string {
  return ORIGIN + pathOf(page.path, language);
}

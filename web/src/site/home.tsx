import { Button } from '@area/ui';
import type { Language } from '@/i18n/i18n';
import { SiteLayout } from './SiteLayout';
import { ORIGIN, type SitePage, texts, urlOf } from './site';

/** The home page: what AREA is, for someone who has never heard of it. */
export const home: SitePage = {
  path: '',
  title: { en: texts.en.home.title, fr: texts.fr.home.title },
  description: { en: texts.en.home.description, fr: texts.fr.home.description },
  image: '/og/default.png',
  imageAlt: { en: texts.en.imageAlt, fr: texts.fr.imageAlt },
  data: (language) => [
    {
      '@type': 'Organization',
      '@id': `${ORIGIN}/#organization`,
      name: 'AREA',
      url: `${ORIGIN}/`,
      logo: `${ORIGIN}/icon-512.png`,
    },
    {
      '@type': 'WebSite',
      '@id': `${ORIGIN}/#website`,
      name: 'AREA',
      url: `${ORIGIN}/`,
      inLanguage: ['en', 'fr'],
      publisher: { '@id': `${ORIGIN}/#organization` },
    },
    {
      '@type': 'WebApplication',
      '@id': `${ORIGIN}/#application`,
      name: 'AREA',
      url: urlOf({ path: '' }, language),
      description: texts[language].home.description,
      inLanguage: language,
      applicationCategory: 'BusinessApplication',
      operatingSystem: 'Any',
      publisher: { '@id': `${ORIGIN}/#organization` },
    },
  ],
  Body: HomePage,
};

function HomePage({ language }: { language: Language }) {
  const t = texts[language];

  return (
    <SiteLayout page={home} language={language}>
      {/* Not PosterTitle: it cuts the title into letters, which a crawler would read one by one. */}
      <h1 className="max-w-[12ch] poster-hero">{t.home.heading}</h1>
      <p className="mt-5 max-w-[60ch] type-body">{t.home.intro}</p>
      <div className="mt-6 flex flex-wrap gap-3">
        <Button href="/register" label={t.signUp} />
        <Button href="/login" variant="line" label={t.logIn} />
      </div>
    </SiteLayout>
  );
}

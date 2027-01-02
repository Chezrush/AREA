import { Link, Logo } from '@area/ui';
import type { ReactNode } from 'react';
import type { Language } from '@/i18n/i18n';
import { pathOf } from './paths';
import { LANGUAGES, type SitePage, texts } from './site';

/** Frame of the public pages. They have no script: everything here is a link. */
export function SiteLayout({
  page,
  language,
  children,
}: {
  page: Pick<SitePage, 'path'>;
  language: Language;
  children: ReactNode;
}) {
  const t = texts[language];

  return (
    <div className="flex min-h-dvh flex-col bg-ground font-web text-ink">
      <a
        href="#main"
        className="sr-only type-body-strong focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-full focus:bg-ink focus:px-5 focus:py-3 focus:text-ground"
      >
        {t.skip}
      </a>
      <header className="mx-auto flex w-full max-w-[1200px] flex-wrap items-center justify-between gap-x-5 gap-y-1 px-5 py-4">
        <a href={pathOf('', language)} className="grid min-h-target content-center">
          <Logo label={t.brand} />
        </a>
        <nav aria-label={t.nav} className="flex flex-wrap items-center gap-x-5">
          {LANGUAGES.filter((other) => other !== language).map((other) => (
            <a
              key={other}
              href={pathOf(page.path, other)}
              hrefLang={other}
              lang={other}
              className="inline-flex min-h-target items-center text-ink underline type-label underline-offset-4"
            >
              {t.otherLanguage}
            </a>
          ))}
          <Link href="/login">{t.logIn}</Link>
        </nav>
      </header>
      <main id="main" className="mx-auto w-full max-w-[1200px] grow px-5 pt-6 pb-9">
        {children}
      </main>
      <footer className="mx-auto w-full max-w-[1200px] px-5 pb-6">
        <nav aria-label={t.footer} className="flex flex-wrap gap-x-5">
          <Link href="/register">{t.signUp}</Link>
          <Link href="/login">{t.logIn}</Link>
          <Link href="/download/area.apk">{t.app}</Link>
        </nav>
      </footer>
    </div>
  );
}

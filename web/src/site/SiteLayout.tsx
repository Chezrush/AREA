import { Button, Link, Logo } from '@area/ui';
import { Moon, Sun } from 'lucide-react';
import type { ReactNode } from 'react';
import type { Language } from '@/i18n/i18n';
import { pathOf } from './paths';
import { LANGUAGES, type SitePage, texts } from './site';

/**
 * Frame of the public pages. Everything here is a link, but the theme switch, which `theme.ts` runs. A
 * page takes the whole width; `site-frame` keeps its content in line with the header.
 */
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
      <header className="site-frame flex min-h-[5rem] flex-wrap items-center justify-between gap-x-5 py-3">
        <a
          href={pathOf('', language)}
          className="flex min-h-target flex-col justify-center [&>svg]:w-auto"
        >
          <Logo label={t.brand} />
        </a>
        <nav aria-label={t.nav} className="flex flex-wrap items-center gap-x-3 sm:gap-x-5">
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
          <button
            type="button"
            data-theme-switch
            aria-label={t.darkTheme}
            className="noscript:hidden grid size-target cursor-pointer place-items-center rounded-full text-ink hover:bg-s2"
          >
            <Moon aria-hidden="true" className="size-5 dark:hidden" />
            <Sun aria-hidden="true" className="hidden size-5 dark:block" />
          </button>
          <span className="max-md:hidden">
            <Button href="/register" variant="ink" size="sm" label={t.signUp} />
          </span>
        </nav>
      </header>
      <main id="main" className="grow">
        {children}
      </main>
      <footer className="site-frame py-6">
        <nav aria-label={t.footer} className="flex flex-wrap gap-x-5">
          <Link href="/register">{t.signUp}</Link>
          <Link href="/login">{t.logIn}</Link>
          <Link href="/download/area.apk">{t.app}</Link>
        </nav>
      </footer>
    </div>
  );
}

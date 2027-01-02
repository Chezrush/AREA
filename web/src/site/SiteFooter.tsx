import { Link, Logo } from '@area/ui';
import type { Language } from '@/i18n/i18n';
import { pathOf } from './paths';
import { LANGUAGES, type SitePage, SOURCE_CODE, texts } from './site';

/** Bottom of the public pages: the name, then every address of the site by subject. */
export function SiteFooter({
  page,
  language,
}: {
  page: Pick<SitePage, 'path'>;
  language: Language;
}) {
  const t = texts[language];
  const { product, account, help, legal } = t.footer;
  const home = pathOf('', language);
  const to = (path: string) => pathOf(path, language);
  const groups = [
    {
      title: product.title,
      links: [
        [`${home}#how`, product.how],
        [`${home}#services`, product.services],
        [`${home}#examples`, product.examples],
        [`${home}#questions`, product.questions],
        ['/download/area.apk', t.app],
      ],
    },
    {
      title: account.title,
      links: [
        ['/register', t.signUp],
        ['/login', t.logIn],
        ['/forgot-password', account.forgotPassword],
      ],
    },
    // The pages of these two groups are still to be written, but for the source code.
    {
      title: help.title,
      links: [
        [to('/contact'), help.contact],
        [to('/accessibility'), help.accessibility],
        [SOURCE_CODE, help.source],
      ],
    },
    {
      title: legal.title,
      links: [
        [to('/terms'), legal.terms],
        [to('/privacy'), legal.privacy],
        [to('/data-request'), legal.dataRequest],
        [to('/cookies'), legal.cookies],
        [to('/legal-notice'), legal.notice],
      ],
    },
  ] as const;

  return (
    <footer className="site-footer">
      <div className="site-frame flex flex-col gap-7">
        <div className="grid gap-7 lg:grid-cols-[auto_1fr] lg:gap-8">
          <div className="flex flex-col gap-4 border-line max-lg:border-b max-lg:pb-7 lg:border-r lg:pr-8">
            <a
              href={home}
              className="flex min-h-target w-fit flex-col justify-center [&>svg]:h-[3.5rem] [&>svg]:w-auto"
            >
              <Logo label={t.brand} />
            </a>
            <p className="type-body">{t.home.heading}</p>
          </div>
          <nav
            aria-label={t.footer.label}
            className="grid grid-cols-[repeat(auto-fit,minmax(min(9.5rem,100%),1fr))] gap-6 lg:grid-cols-2 xl:grid-cols-4 [&_a:not(:hover)]:decoration-transparent"
          >
            {groups.map(({ title, links }) => (
              <div key={title}>
                <h2 className="type-body-strong">{title}</h2>
                <ul className="mt-2">
                  {links.map(([href, text]) => (
                    <li key={href}>
                      <Link href={href}>{text}</Link>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </nav>
        </div>
        <div className="flex flex-wrap items-center justify-between gap-x-6 border-t border-line pt-4">
          <p className="type-label">
            {t.footer.owner} {new Date().getFullYear()}
          </p>
          <ul className="flex flex-wrap gap-x-5">
            {LANGUAGES.map((other) => (
              <li key={other}>
                <a
                  href={pathOf(page.path, other)}
                  hrefLang={other}
                  lang={other}
                  aria-current={other === language ? 'page' : undefined}
                  className="inline-flex min-h-target items-center text-ink type-label underline-offset-4 not-aria-[current=page]:underline"
                >
                  {texts[other].languageName}
                </a>
              </li>
            ))}
          </ul>
        </div>
      </div>
    </footer>
  );
}

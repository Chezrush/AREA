import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, Outlet, useLocation } from 'react-router';
import LanguageSelect from './LanguageSelect';

export default function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const mainRef = useRef<HTMLElement>(null);
  const isFirstRender = useRef(true);

  // A client-side navigation does not reload the page, so screen readers announce nothing.
  // Moving focus to the new page's heading tells them the content changed.
  // Skipped on first load, where the browser already starts at the top of the page.
  useEffect(() => {
    if (isFirstRender.current) {
      isFirstRender.current = false;
      return;
    }
    mainRef.current?.querySelector<HTMLElement>('h1')?.focus();
  }, [pathname]);

  return (
    <>
      <header>
        <nav aria-label={t('nav.label')}>
          <Link to="/">{t('app.title')}</Link>
        </nav>
        <LanguageSelect />
      </header>
      <main ref={mainRef}>
        <Outlet />
      </main>
    </>
  );
}

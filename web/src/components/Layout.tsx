import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, Outlet, useLocation } from 'react-router';
import { LanguageSelect } from '@/components/LanguageSelect';
import styles from '@/components/Layout.module.css';

/**
 * Page frame shared by every route: header with the main navigation and the language picker, then
 * the current page in `<main>`.
 */
export function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const mainRef = useRef<HTMLElement>(null);
  const previousPathname = useRef(pathname);

  // A client-side navigation does not reload the page, so screen readers announce nothing.
  // Moving focus to the new page's heading tells them the content changed.
  // Comparing with the previous address skips the first load, where the browser already starts at
  // the top of the page, even when StrictMode runs the effect twice in development.
  useEffect(() => {
    if (previousPathname.current === pathname) return;
    previousPathname.current = pathname;
    mainRef.current?.querySelector<HTMLElement>('h1')?.focus();
  }, [pathname]);

  return (
    <>
      <header className={styles.header}>
        <nav aria-label={t('layout.nav.default')}>
          <Link to="/" className={styles.brand}>
            {t('layout.brand.default')}
          </Link>
        </nav>
        <LanguageSelect />
      </header>
      <main ref={mainRef} className={styles.main}>
        <Outlet />
      </main>
    </>
  );
}

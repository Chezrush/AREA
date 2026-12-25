import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, NavLink, Outlet, useLocation } from 'react-router';
import { AccountMenu } from '@/components/AccountMenu';
import { Alert } from '@/components/Alert';
import { LanguageSelect } from '@/components/LanguageSelect';
import styles from '@/components/Layout.module.css';
import { useLogout } from '@/features/auth/accountActions';
import { useSession } from '@/features/auth/useSession';
import { errorMessage } from '@/i18n/errorMessage';

/** Frame of every page: the header, then the current page, whose heading gets focus. */
export function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const { data: user } = useSession();
  const logout = useLogout();
  const mainRef = useRef<HTMLElement>(null);
  const previousPathname = useRef(pathname);

  // Screen readers do not announce a client-side navigation: focus tells them the page changed.
  useEffect(() => {
    if (previousPathname.current === pathname) return;
    previousPathname.current = pathname;
    mainRef.current?.querySelector<HTMLElement>('h1')?.focus();
  }, [pathname]);

  return (
    <>
      <a href="#main" className={styles.skip}>
        {t('layout.skip.default')}
      </a>
      <header className={styles.header}>
        <Link to="/" className={styles.brand}>
          {t('layout.brand.default')}
        </Link>
        <nav aria-label={t('layout.nav.default')} className={styles.nav}>
          {user && (
            <>
              <NavLink
                to="/workflows"
                aria-current={pathname === '/workflows' ? 'page' : 'true'}
                className={styles.link ?? ''}
              >
                {t('workflows.title.default')}
              </NavLink>
              <NavLink to="/activity" className={styles.link ?? ''}>
                {t('activity.title.default')}
              </NavLink>
              <NavLink to="/services" className={styles.link ?? ''}>
                {t('services.title.default')}
              </NavLink>
            </>
          )}
          {user === null && (
            <>
              <NavLink to="/login" className={styles.link ?? ''}>
                {t('login.title.default')}
              </NavLink>
              <NavLink to="/register" className={styles.link ?? ''}>
                {t('register.title.default')}
              </NavLink>
            </>
          )}
        </nav>
        <div className={styles.account}>
          {user ? <AccountMenu email={user.email} logout={logout} /> : <LanguageSelect />}
        </div>
      </header>
      <main id="main" ref={mainRef} tabIndex={-1} className={styles.main}>
        {logout.isError && <Alert>{errorMessage(t, logout.error.message)}</Alert>}
        <Outlet />
      </main>
    </>
  );
}

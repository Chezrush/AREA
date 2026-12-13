import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { Link, Outlet, useLocation, useNavigate } from 'react-router';
import { Alert } from '@/components/Alert';
import { Button } from '@/components/Button';
import { LanguageSelect } from '@/components/LanguageSelect';
import styles from '@/components/Layout.module.css';
import { useLogout } from '@/features/auth/accountActions';
import { useSession } from '@/features/auth/useSession';
import { errorMessage } from '@/i18n/errorMessage';

/** Frame of every page: the header, then the current page, whose heading gets focus. */
export function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const navigate = useNavigate();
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
      <header className={styles.header}>
        <nav aria-label={t('layout.nav.default')} className={styles.group}>
          <Link to="/" className={styles.brand}>
            {t('layout.brand.default')}
          </Link>
          {user === null && (
            <>
              <Link to="/login" className={styles.link}>
                {t('login.title.default')}
              </Link>
              <Link to="/register" className={styles.link}>
                {t('register.title.default')}
              </Link>
            </>
          )}
        </nav>
        <div className={styles.group}>
          {user && (
            <>
              <span className={styles.email}>{user.email}</span>
              <Button
                isPending={logout.isPending}
                pendingLabel={t('layout.logout.pending')}
                onPress={() =>
                  // Without the page left behind, which the next user may not be allowed to see.
                  logout.mutate(undefined, {
                    onSuccess: () => navigate('/login', { replace: true }),
                  })
                }
              >
                {t('layout.logout.default')}
              </Button>
            </>
          )}
          <LanguageSelect />
        </div>
      </header>
      <main ref={mainRef} className={styles.main}>
        {logout.isError && <Alert>{errorMessage(t, logout.error.message)}</Alert>}
        <Outlet />
      </main>
    </>
  );
}

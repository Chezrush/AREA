import { useEffect, useRef } from 'react';
import { RouterProvider } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { Outlet, useHref, useLocation, useNavigate } from 'react-router';
import { focusTitle } from '@/components/focusTitle';

/** Root of every page: the links of the library go through the router, and new pages get focus. */
export function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const previousPathname = useRef(pathname);

  // Screen readers do not announce a client-side navigation: focus tells them the page changed.
  useEffect(() => {
    if (previousPathname.current === pathname) return;
    previousPathname.current = pathname;
    focusTitle();
  }, [pathname]);

  return (
    <RouterProvider navigate={(path) => void navigate(path)} useHref={useHref}>
      <a
        href="#main"
        className="sr-only type-body-strong focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-full focus:bg-ink focus:px-5 focus:py-3 focus:text-ground"
      >
        {t('layout.skip.default')}
      </a>
      <Outlet />
    </RouterProvider>
  );
}

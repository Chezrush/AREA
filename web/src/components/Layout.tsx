import { createContext, useContext, useEffect, useRef } from 'react';
import { RouterProvider } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import { Outlet, useHref, useLocation, useNavigate } from 'react-router';
import { leaveTo } from '@/app/leaveTo';
import { focusTitle } from '@/components/focusTitle';
import { useSession } from '@/features/auth/useSession';
import { pathOf } from '@/site/paths';

/**
 * The public home page in the language of a visitor, or `null` for a user. It is another document
 * (src/site/), which the router does not know.
 */
function usePublicHome(): string | null {
  const { i18n } = useTranslation();
  const { data: user } = useSession();
  return user === null ? pathOf('', i18n.resolvedLanguage) : null;
}

/** One reading of the session for all the links: each reading may ask the server again. */
const PublicHome = createContext<string | null>(null);

/** Address that a link shows: "/" is the public home page for a visitor. */
function useAddress(path: string): string {
  const home = useContext(PublicHome);
  const address = useHref(path);
  return path === '/' && home ? home : address;
}

/** Root of every page: the links of the library go through the router, and new pages get focus. */
export function Layout() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const home = usePublicHome();
  const previousPathname = useRef(pathname);

  // Screen readers do not announce a client-side navigation: focus tells them the page changed.
  useEffect(() => {
    if (previousPathname.current === pathname) return;
    previousPathname.current = pathname;
    focusTitle();
  }, [pathname]);

  return (
    <PublicHome value={home}>
      <RouterProvider
        navigate={(path) => (path === '/' && home ? leaveTo(home) : void navigate(path))}
        useHref={useAddress}
      >
        <a
          href="#main"
          className="sr-only type-body-strong focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-50 focus:rounded-full focus:bg-ink focus:px-5 focus:py-3 focus:text-ground"
        >
          {t('layout.skip.default')}
        </a>
        <Outlet />
      </RouterProvider>
    </PublicHome>
  );
}

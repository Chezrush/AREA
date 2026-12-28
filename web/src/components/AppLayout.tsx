import { FormMessage, type NavItem, SideNav } from '@area/ui';
import { Activity, Blocks, Layers } from 'lucide-react';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Outlet, useLocation } from 'react-router';
import { AccountPanel } from '@/components/AccountPanel';
import { HomeLink } from '@/components/HomeLink';
import { VisitorLinks } from '@/components/VisitorLinks';
import { useLogout } from '@/features/auth/accountActions';
import { useSession } from '@/features/auth/useSession';
import { errorMessage } from '@/i18n/errorMessage';

interface AppLayoutProps {
  /** Shown instead of the current route. */
  children?: ReactNode;
}

/** Frame of the application: the navigation of a logged-in user, then the current page. */
export function AppLayout({ children }: AppLayoutProps) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const { data: user } = useSession();
  const logout = useLogout();
  const items: NavItem[] = [
    { id: 'workflows', label: t('workflows.title.default'), icon: Layers, href: '/workflows' },
    { id: 'activity', label: t('activity.title.default'), icon: Activity, href: '/activity' },
    { id: 'services', label: t('services.title.default'), icon: Blocks, href: '/services' },
  ];
  const current = items.find(({ href }) => pathname === href || pathname.startsWith(`${href}/`));

  return (
    <div className={`flex min-h-dvh flex-col bg-ground text-ink ${user ? 'md:flex-row' : ''}`}>
      {user ? (
        <SideNav
          label={t('layout.nav.default')}
          items={items}
          {...(current && { current: current.id, isInside: pathname !== current.href })}
          header={<HomeLink />}
          account={{
            name: t('layout.account.default'),
            detail: user.email,
            initials: user.email.charAt(0).toUpperCase(),
            panel: (close) => <AccountPanel email={user.email} logout={logout} close={close} />,
          }}
        />
      ) : (
        <header className="flex flex-wrap items-center justify-between gap-5 py-[28px] pr-[clamp(20px,4vw,64px)] pl-[clamp(20px,3vw,40px)] max-md:px-4">
          <HomeLink />
          <VisitorLinks />
        </header>
      )}
      <main
        id="main"
        tabIndex={-1}
        className="flex min-w-0 flex-1 flex-col gap-[36px] pt-[44px] pr-[clamp(20px,4vw,64px)] pb-[72px] pl-[clamp(20px,3vw,40px)] outline-none max-md:gap-6 max-md:px-4 max-md:pt-2 max-md:pb-[132px]"
      >
        {logout.isError && <FormMessage>{errorMessage(t, logout.error.message)}</FormMessage>}
        {children ?? <Outlet />}
      </main>
    </div>
  );
}

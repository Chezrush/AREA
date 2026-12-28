import { AuthLayout, PageHeader } from '@area/ui';
import type { ReactNode } from 'react';
import { AppLayout } from '@/components/AppLayout';
import { HomeLink } from '@/components/HomeLink';
import { usePageTitle } from '@/components/usePageTitle';
import { VisitorLinks } from '@/components/VisitorLinks';
import { useSession } from '@/features/auth/useSession';

interface AuthPageProps {
  title: string;
  /** Someone who is logged in can open this page: they then keep their navigation. */
  isOpenToUsers?: boolean;
  /** Content of the card, beside the title. */
  children: ReactNode;
}

/** Frame of the pages that open an account: a large title, and a card with the form. */
export function AuthPage({ title, isOpenToUsers = false, children }: AuthPageProps) {
  const { data: user } = useSession();
  usePageTitle(title);

  if (isOpenToUsers && user) {
    return (
      <AppLayout>
        <PageHeader title={title} size="page" />
        <div className="flex max-w-[28rem] flex-col gap-[18px] rounded-[34px] bg-s1 p-5">
          {children}
        </div>
      </AppLayout>
    );
  }

  return (
    <AuthLayout
      mainId="main"
      logo={<HomeLink />}
      toolbar={<VisitorLinks />}
      title={title}
      cardLabel={title}
    >
      <div className="flex flex-col gap-[18px]">{children}</div>
    </AuthLayout>
  );
}

import { Link } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { useLocation } from 'react-router';
import { LanguageSelect } from '@/components/LanguageSelect';
import { useSession } from '@/features/auth/useSession';

/** Top of the pages outside the application: the ways in for a visitor, and the language. */
export function VisitorLinks() {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const { data: user } = useSession();
  const links = [
    { href: '/login', label: t('login.title.default') },
    { href: '/register', label: t('register.title.default') },
  ].filter(({ href }) => href !== pathname);

  return (
    <div className="flex flex-wrap items-center gap-x-5 gap-y-3">
      {user === null && (
        <nav aria-label={t('layout.nav.default')} className="flex flex-wrap gap-x-5">
          {links.map(({ href, label }) => (
            <Link key={href} href={href}>
              {label}
            </Link>
          ))}
        </nav>
      )}
      <LanguageSelect />
    </div>
  );
}

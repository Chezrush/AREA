import { Button, Link, Text } from '@area/ui';
import { LogOut, ShieldCheck } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { useLocation } from 'react-router';
import { LanguageSelect } from '@/components/LanguageSelect';
import type { useLogout } from '@/features/auth/accountActions';

interface AccountPanelProps {
  email: string;
  logout: ReturnType<typeof useLogout>;
  close: () => void;
}

/** Content of the account panel of the navigation: who is logged in, the language, the logout. */
export function AccountPanel({ email, logout, close }: AccountPanelProps) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const openedOn = useRef(pathname);

  // Following a link of the panel does not close it by itself.
  useEffect(() => {
    if (pathname !== openedOn.current) close();
  }, [pathname, close]);

  return (
    <div className="flex flex-col items-start gap-4 [overflow-wrap:anywhere]">
      <Text variant="label">{t('layout.signedInAs.default', { email })}</Text>
      <Link href="/settings/security" icon={ShieldCheck}>
        {t('security.title.default')}
      </Link>
      <LanguageSelect />
      <Button
        variant="soft"
        size="sm"
        icon={LogOut}
        label={t('layout.logout.default')}
        isPending={logout.isPending}
        pendingLabel={t('layout.logout.pending')}
        // The page says why a logout failed, and the panel hides it from screen readers.
        onPress={() => logout.mutate(undefined, { onError: close })}
      />
    </div>
  );
}

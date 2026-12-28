import { Button, Text } from '@area/ui';
import { LogOut } from 'lucide-react';
import { useTranslation } from 'react-i18next';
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

  return (
    <div className="flex flex-col items-start gap-4 [overflow-wrap:anywhere]">
      <Text variant="label">{t('layout.signedInAs.default', { email })}</Text>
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

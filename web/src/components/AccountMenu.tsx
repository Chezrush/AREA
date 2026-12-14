import { Button as AriaButton, Dialog, DialogTrigger, Popover } from 'react-aria-components';
import { useTranslation } from 'react-i18next';
import styles from '@/components/AccountMenu.module.css';
import { Button } from '@/components/Button';
import { LanguageSelect } from '@/components/LanguageSelect';
import type { useLogout } from '@/features/auth/accountActions';

interface AccountMenuProps {
  email: string;
  logout: ReturnType<typeof useLogout>;
}

/**
 * Button of the header that opens the account panel. It is a dialog and not a menu: for screen
 * readers, a menu holds commands only, and this one holds the language list.
 */
export function AccountMenu({ email, logout }: AccountMenuProps) {
  const { t } = useTranslation();

  return (
    <DialogTrigger>
      <AriaButton className={styles.trigger}>
        {t('layout.account.default')}
        <span aria-hidden="true">▾</span>
      </AriaButton>
      <Popover placement="bottom end" className={styles.popover}>
        <Dialog className={styles.panel}>
          {({ close }) => (
            <>
              <p className={styles.email}>{t('layout.signedInAs.default', { email })}</p>
              <LanguageSelect />
              <Button
                variant="secondary"
                isPending={logout.isPending}
                pendingLabel={t('layout.logout.pending')}
                // The page says why a logout failed, and the panel hides it from screen readers.
                onPress={() => logout.mutate(undefined, { onError: close })}
              >
                {t('layout.logout.default')}
              </Button>
            </>
          )}
        </Dialog>
      </Popover>
    </DialogTrigger>
  );
}

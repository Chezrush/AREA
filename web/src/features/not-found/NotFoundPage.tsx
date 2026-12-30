import { Link, PageHeader } from '@area/ui';
import { useTranslation } from 'react-i18next';
import { usePageTitle } from '@/components/usePageTitle';

/** Page shown for any address that matches no route. */
export function NotFoundPage() {
  const { t } = useTranslation();
  usePageTitle(t('notFound.title.default'));

  return (
    <>
      <PageHeader title={t('notFound.title.default')} intro={t('notFound.message.default')} />
      <div>
        <Link href="/">{t('notFound.homeLink.default')}</Link>
      </div>
    </>
  );
}

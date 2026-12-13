import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { usePageTitle } from '@/components/usePageTitle';

/** Page shown for any address that matches no route. */
export function NotFoundPage() {
  const { t } = useTranslation();
  usePageTitle(t('notFound.title.default'));

  return (
    <>
      <h1 tabIndex={-1}>{t('notFound.title.default')}</h1>
      <p>{t('notFound.message.default')}</p>
      <p>
        <Link to="/">{t('notFound.homeLink.default')}</Link>
      </p>
    </>
  );
}

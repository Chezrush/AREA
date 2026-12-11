import { useTranslation } from 'react-i18next';
import { Link } from 'react-router';
import { usePageTitle } from '@/components/usePageTitle';

/** Page shown for any address that matches no route. */
export function NotFoundPage() {
  const { t } = useTranslation();
  usePageTitle(t('notFound.heading.text'));

  return (
    <>
      <h1 tabIndex={-1}>{t('notFound.heading.text')}</h1>
      <p>{t('notFound.message.text')}</p>
      <p>
        <Link to="/">{t('notFound.homeLink.text')}</Link>
      </p>
    </>
  );
}

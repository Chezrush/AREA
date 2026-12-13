import { useTranslation } from 'react-i18next';
import { usePageTitle } from '@/components/usePageTitle';

/** Home page, at `/`. */
export function HomePage() {
  const { t } = useTranslation();
  usePageTitle(t('home.title.default'));

  return (
    <>
      <h1 tabIndex={-1}>{t('home.title.default')}</h1>
      <p>{t('home.welcome.default')}</p>
    </>
  );
}

import { useTranslation } from 'react-i18next';
import { usePageTitle } from '@/components/usePageTitle';

/** Home page, at `/`. */
export function HomePage() {
  const { t } = useTranslation();
  usePageTitle(t('home.heading.text'));

  return (
    <>
      <h1 tabIndex={-1}>{t('home.heading.text')}</h1>
      <p>{t('home.intro.text')}</p>
    </>
  );
}

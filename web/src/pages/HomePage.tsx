import { useTranslation } from 'react-i18next';
import { usePageTitle } from '../hooks/usePageTitle';

export default function HomePage() {
  const { t } = useTranslation();
  usePageTitle(t('home.title'));

  return (
    <>
      <h1 tabIndex={-1}>{t('home.title')}</h1>
      <p>{t('home.intro')}</p>
    </>
  );
}

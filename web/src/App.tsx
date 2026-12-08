import { useTranslation } from 'react-i18next';
import LanguageSelect from './components/LanguageSelect';

export default function App() {
  const { t } = useTranslation();

  return (
    <>
      <header>
        <LanguageSelect />
      </header>
      <main>
        <h1>{t('app.title')}</h1>
      </main>
    </>
  );
}

import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';

// Each page gets its own <title> (WCAG 2.4.2), updated when the language changes.
export function usePageTitle(page: string): void {
  const { t } = useTranslation();
  const title = t('app.pageTitle', { page });

  useEffect(() => {
    document.title = title;
  }, [title]);
}

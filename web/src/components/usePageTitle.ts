import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';

/**
 * Sets the document title to `<page> · AREA`, so each page has its own title (WCAG 2.4.2).
 * The title follows language changes.
 *
 * @param page - Translated name of the current page.
 */
export function usePageTitle(page: string): void {
  const { t } = useTranslation();
  const title = t('layout.pageTitle.default', { page });

  useEffect(() => {
    document.title = title;
  }, [title]);
}

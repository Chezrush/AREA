import type { ReactNode } from 'react';
import { I18nProvider } from 'react-aria-components';
import { I18nextProvider, useTranslation } from 'react-i18next';
import { i18n } from '@/i18n/i18n';

/** Props of {@link Providers}. */
export interface ProvidersProps {
  /** The application, or the part of it under test. */
  children: ReactNode;
}

/**
 * Context shared by the whole application: translations, and the locale React Aria uses for its
 * own announcements. The data client (TanStack Query) joins here with CTR-6.
 */
export function Providers({ children }: ProvidersProps) {
  return (
    <I18nextProvider i18n={i18n}>
      <AriaLocale>{children}</AriaLocale>
    </I18nextProvider>
  );
}

// React Aria translates its hidden labels (such as a popover's "Dismiss" button) from its own
// locale, which defaults to the browser's: keep it on the language chosen in the interface.
function AriaLocale({ children }: ProvidersProps) {
  const { i18n: current } = useTranslation();
  return (
    <I18nProvider locale={current.resolvedLanguage ?? current.language}>{children}</I18nProvider>
  );
}

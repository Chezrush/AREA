import { ThemeProvider } from '@area/ui';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { type ReactNode, useState } from 'react';
import { I18nProvider } from 'react-aria-components';
import { I18nextProvider, useTranslation } from 'react-i18next';
import { i18n } from '@/i18n/i18n';

interface ProvidersProps {
  children: ReactNode;
}

/** Context shared by the whole application: server data, translations, theme and React Aria's locale. */
export function Providers({ children }: ProvidersProps) {
  const [queryClient] = useState(
    () => new QueryClient({ defaultOptions: { queries: { retry: 1 } } }),
  );

  return (
    <QueryClientProvider client={queryClient}>
      <I18nextProvider i18n={i18n}>
        <ThemeProvider>
          <AriaLocale>{children}</AriaLocale>
        </ThemeProvider>
      </I18nextProvider>
    </QueryClientProvider>
  );
}

/** Keeps React Aria's hidden labels in the language of the interface, not the browser's. */
function AriaLocale({ children }: ProvidersProps) {
  const { i18n: current } = useTranslation();
  return (
    <I18nProvider locale={current.resolvedLanguage ?? current.language}>{children}</I18nProvider>
  );
}

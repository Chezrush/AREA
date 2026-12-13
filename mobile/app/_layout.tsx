import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { followDeviceLanguage } from '@/i18n';

/** Root navigator: a native stack holding every screen, plus the status bar and the data client. */
export default function RootLayout() {
  useEffect(followDeviceLanguage, []);
  const [queryClient] = useState(() => new QueryClient());

  return (
    <QueryClientProvider client={queryClient}>
      <Stack />
      {/* The app only has a light theme: "auto" would draw white icons on the white header in dark mode. */}
      <StatusBar style="dark" />
    </QueryClientProvider>
  );
}

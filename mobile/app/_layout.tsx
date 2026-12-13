import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { ServerAddressProvider, useServerAddress } from '@/features/server/ServerAddressProvider';
import { followDeviceLanguage } from '@/i18n';

/** Root of the app: the data client, the server address, the navigator and the status bar. */
export default function RootLayout() {
  useEffect(followDeviceLanguage, []);
  const [queryClient] = useState(() => new QueryClient());

  return (
    <QueryClientProvider client={queryClient}>
      <ServerAddressProvider>
        <RootStack />
      </ServerAddressProvider>
      {/* The app only has a light theme: "auto" would draw white icons on the white header in dark mode. */}
      <StatusBar style="dark" />
    </QueryClientProvider>
  );
}

/** Every screen needs a server: until one is saved, the server screen is the only one. */
function RootStack() {
  const { address, ready } = useServerAddress();
  if (!ready) {
    return null;
  }

  return (
    <Stack>
      <Stack.Protected guard={address !== null} redirectTo="server">
        <Stack.Screen name="index" />
      </Stack.Protected>
      <Stack.Screen name="server" />
    </Stack>
  );
}

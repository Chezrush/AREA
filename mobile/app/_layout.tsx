import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { SessionProvider, useSession } from '@/features/auth/SessionProvider';
import { useForgetOnSignOut } from '@/features/auth/useForgetOnSignOut';
import { PendingRecoveryCodes } from '@/features/security/PendingRecoveryCodes';
import { ServerAddressProvider, useServerAddress } from '@/features/server/ServerAddressProvider';
import { retryApiCall } from '@/features/workflows/workflowsApi';
import { followDeviceLanguage } from '@/i18n';

/** Root of the app: the data client, the server address, the navigator and the status bar. */
export default function RootLayout() {
  useEffect(followDeviceLanguage, []);
  const [queryClient] = useState(
    () => new QueryClient({ defaultOptions: { queries: { retry: retryApiCall } } }),
  );

  return (
    <QueryClientProvider client={queryClient}>
      <ServerAddressProvider>
        <SessionProvider>
          <RootStack />
          <PendingRecoveryCodes />
        </SessionProvider>
      </ServerAddressProvider>
      {/* The app only has a light theme: "auto" would draw white icons on the white header in dark mode. */}
      <StatusBar style="dark" />
    </QueryClientProvider>
  );
}

/**
 * Every screen needs a server, then a session: server screen first, then login or registration,
 * then the app. The server screen stays reachable to change the address.
 */
function RootStack() {
  const server = useServerAddress();
  const session = useSession();
  useForgetOnSignOut();
  if (!server.ready || !session.ready) {
    return null;
  }
  const hasServer = server.address !== null;

  return (
    <Stack>
      <Stack.Protected
        guard={hasServer && session.signedIn}
        redirectTo={hasServer ? 'login' : 'server'}
      >
        <Stack.Screen name="index" />
        <Stack.Screen name="settings" />
        <Stack.Screen name="security" />
        <Stack.Screen name="workflows/[id]" />
      </Stack.Protected>
      <Stack.Protected
        guard={hasServer && !session.signedIn}
        redirectTo={hasServer ? 'index' : 'server'}
      >
        <Stack.Screen name="login" />
        <Stack.Screen name="register" />
        <Stack.Screen name="forgot-password" />
        <Stack.Screen name="reset-password" />
      </Stack.Protected>
      <Stack.Screen name="server" />
    </Stack>
  );
}

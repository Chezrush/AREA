import { ThemeProvider, useTheme } from '@area/ui-native';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useFonts } from 'expo-font';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { type ReactNode, useEffect, useState } from 'react';
import { Platform } from 'react-native';
import { refetchOnReturn } from '@/api/refetchOnReturn';
import { SessionProvider, useSession } from '@/features/auth/SessionProvider';
import { Launch } from '@/features/launch/Launch';
import { PendingRecoveryCodes } from '@/features/security/PendingRecoveryCodes';
import { ServerAddressProvider, useServerAddress } from '@/features/server/ServerAddressProvider';
import { retryApiCall } from '@/features/workflows/workflowsApi';
import { restoreLanguage } from '@/i18n/languagePreference';
import { ThemePreferenceProvider, useThemePreference } from '@/theme/ThemePreferenceProvider';

/** Root of the app: the data client, the theme, the server address, the navigator and the status bar. */
export default function RootLayout() {
  const [queryClient] = useState(
    () => new QueryClient({ defaultOptions: { queries: { retry: retryApiCall } } }),
  );
  useEffect(refetchOnReturn, []);

  return (
    <QueryClientProvider client={queryClient}>
      <ThemePreferenceProvider>
        <ChosenTheme>
          <ServerAddressProvider>
            <SessionProvider>
              <RootStack />
              <PendingRecoveryCodes />
            </SessionProvider>
          </ServerAddressProvider>
          <StatusBar style="auto" />
        </ChosenTheme>
      </ThemePreferenceProvider>
    </QueryClientProvider>
  );
}

/**
 * Gives the chosen theme to AREA UI. The system reports a forced theme one step late, so the choice
 * is passed directly.
 */
function ChosenTheme({ children }: { children: ReactNode }) {
  const { preference } = useThemePreference();
  return (
    <ThemeProvider {...(preference !== 'system' && { scheme: preference })}>
      {children}
    </ThemeProvider>
  );
}

/**
 * Every screen needs a server, then a session: server screen first, then login or registration,
 * then the app. The server screen stays reachable to change the address.
 */
function RootStack() {
  const theme = useThemePreference();
  const { colors, scheme } = useTheme();
  const server = useServerAddress();
  const session = useSession();
  const [hasLanguage, setHasLanguage] = useState(false);
  useEffect(() => {
    void restoreLanguage().finally(() => setHasLanguage(true));
  }, []);
  const [fontLoaded, fontError] = useFonts({
    'AREAPoster-Black': require('@area/ui-native/fonts/AREAPoster-Black.ttf'),
  });
  // Without its poster font the app still works, with the font of the system.
  const hasFont = fontLoaded || fontError !== null;
  const isReady = theme.ready && server.ready && session.ready && hasLanguage && hasFont;
  const hasServer = server.address !== null;

  return (
    <Launch isReady={isReady}>
      {isReady ? (
        <Stack
          screenOptions={{
            // Each screen draws its own top, as AREA UI does.
            headerShown: false,
            // iOS reads the system bar from the screen; Android from the StatusBar component.
            ...(Platform.OS === 'ios' && { statusBarStyle: scheme === 'dark' ? 'light' : 'dark' }),
            contentStyle: { backgroundColor: colors.ground },
          }}
        >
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
      ) : null}
    </Launch>
  );
}

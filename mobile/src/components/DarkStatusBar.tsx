import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { Platform } from 'react-native';

/** Dark writing in the system bar, for a screen with a syrup on top: it is light in both themes. */
export function DarkStatusBar() {
  // iOS only reads the option of the screen. On Android both would write to the same window.
  return Platform.OS === 'ios' ? (
    <Stack.Screen options={{ statusBarStyle: 'dark' }} />
  ) : (
    <StatusBar style="dark" />
  );
}

import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { followDeviceLanguage } from '@/i18n';

/** Root navigator: a native stack holding every screen, plus the status bar. */
export default function RootLayout() {
  useEffect(followDeviceLanguage, []);

  return (
    <>
      <Stack />
      {/* The app only has a light theme: "auto" would draw white icons on the white header in dark mode. */}
      <StatusBar style="dark" />
    </>
  );
}

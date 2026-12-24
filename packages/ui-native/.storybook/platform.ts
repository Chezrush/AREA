import { Platform } from 'react-native';

// Components read Platform.OS when their module loads, so a browser cannot switch it afterwards.
// A screen story whose id ends in "android" therefore loads the preview as Android.
const isScreen = (id: string) => id.startsWith('mobile-screens-');
const isAndroidStory = (id: string) => isScreen(id) && id.endsWith('android');

if (isAndroidStory(new URLSearchParams(window.location.search).get('id') ?? '')) {
  (Platform as { OS: string }).OS = 'android';
}

/** Loads the preview again when a screen story needs the other platform. */
export function keepPlatform(id: string) {
  // Component stories are drawn as on iOS: coming from an Android screen reloads too.
  if (isAndroidStory(id) === (Platform.OS === 'android')) return;
  const url = new URL(window.location.href);
  url.searchParams.set('id', id);
  window.location.replace(url);
}

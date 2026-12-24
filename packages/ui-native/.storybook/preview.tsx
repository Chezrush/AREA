// First: the theme measures touch targets for the platform when it loads.
import './platform';
import type { Preview } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import poster from '../fonts/AREAPoster-Black.ttf?url';
import { ThemeProvider } from '../src/theme';
import { keepPlatform } from './platform';

// React Native registers fonts natively; the browser needs a rule. The text is our own.
const face = new FontFace('AREAPoster-Black', `url(${poster})`);
document.fonts.add(face);
void face.load();

const schemes = ['light', 'dark'] as const;

const preview: Preview = {
  decorators: [
    (Story, context) => {
      keepPlatform(context.id);
      // `&scheme=light` shows one theme only, such as in a frame that compares two screens.
      const asked = new URLSearchParams(window.location.search).get('scheme');
      const shown = schemes.filter((scheme) => asked === null || scheme === asked);
      // Phones stand side by side, components one above the other.
      const isScreen = context.parameters.screen === true;
      return (
        <View style={{ gap: 16, ...(isScreen && { flexDirection: 'row', flexWrap: 'wrap' }) }}>
          {shown.map((scheme) => (
            <ThemeProvider key={scheme} scheme={scheme}>
              <Story />
            </ThemeProvider>
          ))}
        </View>
      );
    },
  ],
};

export default preview;

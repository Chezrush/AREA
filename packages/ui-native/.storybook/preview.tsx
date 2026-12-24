import type { Preview } from '@storybook/react-native-web-vite';
import { View } from 'react-native';
import poster from '../fonts/AREAPoster-Black.ttf?url';
import { ThemeProvider } from '../src/theme';

// React Native registers fonts natively; the browser needs a rule. The text is our own.
const face = new FontFace('AREAPoster-Black', `url(${poster})`);
document.fonts.add(face);
void face.load();

const preview: Preview = {
  decorators: [
    (Story) => (
      <View style={{ gap: 16 }}>
        {(['light', 'dark'] as const).map((scheme) => (
          <ThemeProvider key={scheme} scheme={scheme}>
            <Story />
          </ThemeProvider>
        ))}
      </View>
    ),
  ],
};

export default preview;

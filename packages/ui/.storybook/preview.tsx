import type { Preview } from '@storybook/react-vite';
import { type ThemeChoice, ThemeProvider } from '../src/index';
import '../src/styles.css';

const preview: Preview = {
  globalTypes: {
    theme: {
      description: 'Theme',
      toolbar: { title: 'Theme', items: ['system', 'light', 'dark'], dynamicTitle: true },
    },
  },
  initialGlobals: { theme: 'system' },
  decorators: [
    (Story, context) => {
      const theme = context.globals.theme as ThemeChoice;
      return (
        // The key remounts the provider, which reads its default only once.
        <ThemeProvider key={theme} defaultTheme={theme} storageKey={null}>
          <Story />
        </ThemeProvider>
      );
    },
  ],
};

export default preview;

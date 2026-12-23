import type { Preview } from '@storybook/react-vite';
import { type ThemeChoice, ThemeProvider } from '../src/index';
import '../src/styles.css';

const preview: Preview = {
  globalTypes: {
    theme: {
      description: 'Theme',
      toolbar: { title: 'Theme', items: ['both', 'system', 'light', 'dark'], dynamicTitle: true },
    },
  },
  initialGlobals: { theme: 'both' },
  decorators: [
    (Story, context) => {
      if (context.globals.theme === 'both') {
        // tokens.css reads data-theme on any element, so both themes render on one page.
        return (
          <div className="grid gap-4">
            {(['light', 'dark'] as const).map((theme) => (
              <div key={theme} data-theme={theme} className="bg-ground p-5 text-ink">
                <Story />
              </div>
            ))}
          </div>
        );
      }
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

import { fileURLToPath } from 'node:url';
import type { StorybookConfig } from '@storybook/react-native-web-vite';

const config: StorybookConfig = {
  framework: '@storybook/react-native-web-vite',
  stories: ['../src/**/*.stories.tsx'],
  // react-native-svg imports the asset registry of React Native, which a browser bundle lacks.
  viteFinal: (vite) => ({
    ...vite,
    resolve: {
      ...vite.resolve,
      alias: {
        '@react-native/assets-registry/registry': fileURLToPath(
          new URL('./assets-stub.ts', import.meta.url),
        ),
      },
    },
  }),
};

export default config;

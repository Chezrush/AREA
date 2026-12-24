import type { StorybookConfig } from '@storybook/react-vite';

const config: StorybookConfig = {
  addons: [
    {
      name: 'addon-storybook-sync',
      options: {
        port: Number(process.env.WEBSTORM_ADDON_STORYBOOK_SYNC_PORT) || undefined,
      },
    },
  ],
  framework: '@storybook/react-vite',
  stories: ['../src/**/*.stories.tsx'],
};

export default config;

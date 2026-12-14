import { defineConfig, devices } from '@playwright/test';

const url = 'http://localhost:4174';

export default defineConfig({
  testDir: './e2e',
  reporter: 'list',
  use: { ...devices['Desktop Chrome'], baseURL: url, locale: 'en-GB' },
  // The checks read the production build: what users get, with its minified CSS.
  webServer: { command: 'vite build && vite preview --port 4174 --strictPort', url },
});

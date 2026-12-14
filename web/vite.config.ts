import react from '@vitejs/plugin-react';
import { loadEnv } from 'vite';
import { defineConfig } from 'vitest/config';

export default defineConfig(({ mode }) => {
  // Empty prefix: also reads variables not exposed to the browser, such as API_PROXY_TARGET.
  const env = loadEnv(mode, '.', '');
  // In development, /api goes to Traefik as in production: same origin, no CORS.
  const proxy = { '/api': env.API_PROXY_TARGET || 'http://localhost:8080' };

  return {
    plugins: [react()],
    // The @/ alias is declared once, in tsconfig.json.
    resolve: { tsconfigPaths: true },
    server: { proxy },
    preview: { proxy },
    test: {
      environment: 'jsdom',
      // The files of e2e/ belong to Playwright.
      include: ['src/**/*.test.{ts,tsx}'],
      setupFiles: ['./src/test/setup.ts'],
      // Vitest empties CSS files by default; the contrast test reads the real tokens.
      css: { include: [/styles\/tokens\.css/] },
    },
  };
});

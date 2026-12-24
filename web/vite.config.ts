import { readFileSync } from 'node:fs';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { loadEnv, type Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

/** The fonts of @area/ui are under the SIL Open Font License, which follows the served files. */
function fontLicences(): Plugin {
  const licences = {
    'licenses/area-poster-OFL.txt': '../packages/ui/src/fonts/OFL.txt',
    'licenses/inter-OFL.txt': '../packages/ui/node_modules/@fontsource-variable/inter/LICENSE',
  };
  return {
    name: 'area-font-licences',
    generateBundle() {
      for (const [fileName, path] of Object.entries(licences)) {
        const source = readFileSync(new URL(path, import.meta.url), 'utf8');
        this.emitFile({ type: 'asset', fileName, source });
      }
    },
  };
}

/** The logo of the emails, which mail clients load from the address of the web client. */
function brandImages(): Plugin {
  return {
    name: 'area-brand-images',
    generateBundle() {
      for (const name of ['area-ink.png', 'area-orgeat.png']) {
        const path = `../packages/ui-tokens/logos/png/${name}`;
        const source = readFileSync(new URL(path, import.meta.url));
        this.emitFile({ type: 'asset', fileName: `brand/${name}`, source });
      }
    },
  };
}

export default defineConfig(({ mode }) => {
  // Empty prefix: also reads variables not exposed to the browser, such as API_PROXY_TARGET.
  const env = loadEnv(mode, '.', '');
  // In development, /api goes to Traefik as in production: same origin, no CORS.
  const proxy = { '/api': env.API_PROXY_TARGET || 'http://localhost:8080' };

  return {
    plugins: [react(), tailwindcss(), fontLicences(), brandImages()],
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

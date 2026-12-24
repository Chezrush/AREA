// Opens react-email's preview of every email in the browser, filled with its sample data.
// Usage: node scripts/preview.ts [en|fr] [port]
import { spawn } from 'node:child_process';
import { cp, mkdir } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { createServer } from 'node:net';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const [lang = 'en', port = '3000'] = process.argv.slice(2);
if (!['en', 'fr'].includes(lang) || !/^\d+$/.test(port)) {
  console.error('Usage: node scripts/preview.ts [en|fr] [port]');
  process.exit(1);
}
// The preview would move to another port, and the logo and the font would point to the old one.
const isFree = await new Promise<boolean>((resolve) => {
  const probe = createServer()
    .once('error', () => resolve(false))
    .listen(Number(port), () => probe.close(() => resolve(true)));
});
if (!isFree) {
  console.error(`Port ${port} is taken: pnpm preview ${lang} <another port>`);
  process.exit(1);
}

// The preview serves the static/ folder beside the emails: the logo and the poster font go there.
const files = join(root, 'src/emails/static');
const brand = join(files, 'brand');
await mkdir(brand, { recursive: true });
for (const name of ['area-ink.png', 'area-orgeat.png']) {
  await cp(join(root, '../ui-tokens/logos/png', name), join(brand, name));
}

await cp(join(root, '../ui-native/fonts/AREAPoster-Black.ttf'), join(files, 'poster.ttf'));

const require = createRequire(import.meta.url);
const cli = join(dirname(require.resolve('react-email')), 'cli/index.mjs');
const preview = spawn(process.execPath, [cli, 'dev', '--dir', 'src/emails', '--port', port], {
  cwd: root,
  stdio: 'inherit',
  env: {
    ...process.env,
    NEXT_TELEMETRY_DISABLED: '1',
    AREA_PREVIEW_LANG: lang,
    AREA_PREVIEW_ASSETS: `http://localhost:${port}/static`,
    AREA_PREVIEW_FONT: `http://localhost:${port}/static/poster.ttf`,
  },
});
preview.on('exit', (code) => process.exit(code ?? 0));

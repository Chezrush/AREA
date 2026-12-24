// Writes every email as static HTML and plain text, filled with its sample data.
// Usage: node scripts/export.ts [output directory] [address of the poster font]
import { cp, mkdir, writeFile } from 'node:fs/promises';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createViteServer } from 'vitest/node';
import type { BrandProps, MailTemplate } from '../src/index.ts';

const root = fileURLToPath(new URL('..', import.meta.url));
const [output = join(root, 'dist'), posterFontUrl] = process.argv.slice(2);

// Node cannot read JSX on its own: Vite, already here for the tests, loads the templates.
const server = await createViteServer({
  root,
  configFile: false,
  logLevel: 'error',
  server: { middlewareMode: true, ws: false, watch: null },
});
try {
  const { templates, renderMail } = (await server.ssrLoadModule(
    '/src/index.ts',
  )) as typeof import('../src/index.ts');
  const directory = resolve(output);
  for (const lang of ['en', 'fr'] as const) {
    await mkdir(join(directory, lang), { recursive: true });
    for (const [name, template] of Object.entries(templates)) {
      // Each template pairs its own samples: the union of the templates cannot express it.
      const mail = template as unknown as MailTemplate<BrandProps>;
      const props = {
        ...mail.samples[lang],
        ...(posterFontUrl === undefined ? {} : { posterFontUrl }),
      };
      const { html, text, subject } = await renderMail(mail, props, lang);
      // The exported files are opened from disk: their images come from the folder beside them.
      const local = html.replaceAll(`${mail.samples[lang].assetsUrl}/brand/`, '../brand/');
      await writeFile(join(directory, lang, `${name}.html`), local);
      await writeFile(join(directory, lang, `${name}.txt`), `${subject}\n\n${text}\n`);
    }
  }
  await mkdir(join(directory, 'brand'), { recursive: true });
  for (const name of ['area-ink.png', 'area-orgeat.png']) {
    await cp(join(root, '../ui-tokens/logos/png', name), join(directory, 'brand', name));
  }
  console.log(`Wrote ${Object.keys(templates).length} emails in two languages to ${directory}`);
} finally {
  await server.close();
}

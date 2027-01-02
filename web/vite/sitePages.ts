import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import type { IncomingMessage as Request, ServerResponse as Response } from 'node:http';
import { dirname, extname, join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { build, type Plugin, type ViteDevServer } from 'vite';

type Render = (links: string) => Record<string, string>;

const TYPES: Record<string, string> = {
  '.html': 'text/html',
  '.txt': 'text/plain',
  '.xml': 'text/xml',
};

const root = join(import.meta.dirname, '..');
const output = join(root, 'dist/site');
/** The code that renders the pages, used during the build only. */
const rendererDir = join(root, 'dist/renderer');

async function renderer(server: ViteDevServer): Promise<Render> {
  const { renderSite } = await server.ssrLoadModule('/src/site/render.tsx');
  return renderSite;
}

/** Answers with the file of an address, as nginx/default.conf does. */
function answer(files: Record<string, string>, { url = '/', headers }: Request, res: Response) {
  const path = url.split('?')[0]?.slice(1) ?? '';
  // "/" opens the application for a browser that holds a session.
  if (path === '' && headers.cookie?.includes('__Host-area_session=')) return false;
  const file = [path, `pages/${path || 'index'}.html`].find((name) => Object.hasOwn(files, name));
  if (file === undefined) return false;
  res.setHeader('Content-Type', `${TYPES[extname(file)]}; charset=utf-8`);
  res.end(files[file]?.replaceAll('https://area.invalid', `http://${headers.host}`));
  return true;
}

/** The scripts of the public pages: the theme, before they are drawn, then the scroll, once they are read. */
const THEME = 'src/site/theme.ts';
const SMOOTH = 'src/site/smooth.ts';

function builtScript(name: string): string {
  const file = readdirSync(join(root, 'dist/app/assets')).find(
    (asset) => asset.startsWith(`${name}-`) && asset.endsWith('.js'),
  );
  if (!file) throw new Error(`no ${name}-*.js in dist/app/assets`);
  return file;
}

function themeScript(): string {
  const file = builtScript('theme');
  // Loaded as a classic script: a module waits for the end of the page, which shows the other theme first.
  if (/\b(import|export)\b/.test(readFileSync(join(root, 'dist/app/assets', file), 'utf8'))) {
    throw new Error(`${THEME} must not import or export a value`);
  }
  return `<script src="/assets/${file}"></script>`;
}

const smoothScript = () => `<script type="module" src="/assets/${builtScript('smooth')}"></script>`;

/** The two fonts that every public page shows at once, asked for before the stylesheet is read. */
function fontPreloads(): string[] {
  const assets = readdirSync(join(root, 'dist/app/assets'));
  return ['area-poster-', 'inter-latin-opsz-'].map((prefix) => {
    const file = assets.find((name) => name.startsWith(prefix) && name.endsWith('.woff2'));
    if (!file) throw new Error(`no font ${prefix}*.woff2 in dist/app/assets`);
    return `<link rel="preload" href="/assets/${file}" as="font" type="font/woff2" crossorigin>`;
  });
}

/**
 * Writes the public pages in `dist/site/` after the build of the application, whose stylesheet they
 * share. They are complete HTML: their scripts set the theme and smooth the wheel. The dev and preview servers show them too.
 */
export function sitePages(): Plugin[] {
  return [writePages(), servePages()];
}

function servePages(): Plugin {
  return {
    name: 'area-site-serve',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        // The modules of the application and the API: nothing to render.
        if (/^\/(@|src|node_modules|api|og)/.test(req.url ?? '')) return next();
        renderer(server)
          .then((render) => {
            // A module here: the dev server leaves an empty export in the file, which a classic script refuses.
            const files = render(
              `<script type="module" blocking="render" src="/${THEME}"></script><script type="module" src="/${SMOOTH}"></script><link rel="stylesheet" href="/src/styles/index.css">`,
            );
            if (!answer(files, req, res)) next();
          })
          .catch(next);
      });
    },
    configurePreviewServer(server) {
      const names = readdirSync(output, { recursive: true, encoding: 'utf8' }).filter(extname);
      const files = Object.fromEntries(
        names.map((name) => [name, readFileSync(join(output, name), 'utf8')]),
      );
      server.middlewares.use((req, res, next) => {
        if (!answer(files, req, res)) next();
      });
    },
  };
}

function writePages(): Plugin {
  let isBuilt = false;
  return {
    name: 'area-site-write',
    // Not for the build below, which would start another one.
    apply: (_, { command, isSsrBuild }) => command === 'build' && !isSsrBuild,
    buildStart() {
      this.emitFile({ type: 'chunk', id: join(root, THEME), name: 'theme' });
      this.emitFile({ type: 'chunk', id: join(root, SMOOTH), name: 'smooth' });
    },
    writeBundle() {
      isBuilt = true;
    },
    closeBundle: {
      sequential: true,
      async handler() {
        // Also called when the build fails, whose error must stay the one shown.
        if (!isBuilt) return;
        const shell = readFileSync(join(root, 'dist/app/index.html'), 'utf8');
        const stylesheet = shell.match(/<link rel="stylesheet"[^>]*>/)?.[0];
        if (!stylesheet) throw new Error('dist/app/index.html loads no stylesheet');
        const links = [themeScript(), ...fontPreloads(), stylesheet, smoothScript()].join('\n');
        rmSync(output, { recursive: true, force: true });
        try {
          // A build of its own, so that the pages name the images as the build of the application does.
          await build({
            root,
            logLevel: 'warn',
            build: { ssr: 'src/site/render.tsx', outDir: rendererDir, emptyOutDir: true },
          });
          const { renderSite }: { renderSite: Render } = await import(
            pathToFileURL(join(rendererDir, 'render.js')).href
          );
          const files = { ...renderSite(links), 'app.html': shell };
          for (const [, path = ''] of Object.values(files)
            .join()
            .matchAll(/"(\/assets\/[^"]+)"/g)) {
            if (!existsSync(join(root, 'dist/app', path))) throw new Error(`${path} is not built`);
          }
          for (const [name, content] of Object.entries(files)) {
            const path = join(output, name);
            mkdirSync(dirname(path), { recursive: true });
            writeFileSync(path, content);
          }
        } finally {
          rmSync(rendererDir, { recursive: true, force: true });
        }
      },
    },
  };
}

import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import type { IncomingMessage as Request, ServerResponse as Response } from 'node:http';
import { dirname, extname, join } from 'node:path';
import { createServer, type Plugin, type ViteDevServer } from 'vite';

type Render = (links: string) => Record<string, string>;

const TYPES: Record<string, string> = {
  '.html': 'text/html',
  '.txt': 'text/plain',
  '.xml': 'text/xml',
};

const root = join(import.meta.dirname, '..');
const output = join(root, 'dist/site');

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

/**
 * Writes the public pages in `dist/site/` after the build of the application, whose stylesheet they
 * share. They are complete HTML, without a script. The dev and preview servers show them too.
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
            const files = render('<link rel="stylesheet" href="/src/styles/index.css">');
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
    // Not on the server opened below: closing it would call this again.
    apply: 'build',
    writeBundle() {
      isBuilt = true;
    },
    closeBundle: {
      sequential: true,
      async handler() {
        // Also called when the build fails, whose error must stay the one shown.
        if (!isBuilt) return;
        const shell = readFileSync(join(root, 'dist/app/index.html'), 'utf8');
        const links = shell.match(/<link rel="stylesheet"[^>]*>/g)?.join('\n');
        if (!links) throw new Error('dist/app/index.html loads no stylesheet');
        const server = await createServer({
          root,
          server: { middlewareMode: true, hmr: false, watch: null },
          appType: 'custom',
          logLevel: 'error',
        });
        try {
          const files = { ...(await renderer(server))(links), 'app.html': shell };
          rmSync(output, { recursive: true, force: true });
          for (const [name, content] of Object.entries(files)) {
            const path = join(output, name);
            mkdirSync(dirname(path), { recursive: true });
            writeFileSync(path, content);
          }
        } finally {
          await server.close();
        }
      },
    },
  };
}

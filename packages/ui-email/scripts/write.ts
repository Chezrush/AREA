import { mkdir, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { createViteServer } from 'vitest/node';
import type { brandAssets } from './assets.ts';

/** Writes the brand/ folder that the emails load their images and font from. */
export async function writeBrandAssets(directory: string): Promise<void> {
  // Vite loads the drawing code: it imports workspace packages that Node cannot strip on its own.
  const server = await createViteServer({
    configFile: false,
    logLevel: 'error',
    server: { middlewareMode: true, ws: false, watch: null },
  });
  try {
    const module = await server.ssrLoadModule(join(import.meta.dirname, 'assets.ts'));
    const assets = await (module.brandAssets as typeof brandAssets)();
    for (const { name, source } of assets) {
      const path = join(directory, name);
      await mkdir(dirname(path), { recursive: true });
      await writeFile(path, source);
    }
  } finally {
    await server.close();
  }
}

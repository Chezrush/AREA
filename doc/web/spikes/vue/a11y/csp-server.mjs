// Sert ../dist avec une CSP stricte, pour vérifier que le build n'a besoin ni d'inline ni d'eval.
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const PORT = Number(process.env.PORT ?? 4175);
const API = process.env.API ?? 'http://localhost:8082';
const root = fileURLToPath(new URL('../dist/', import.meta.url));
const CSP = `default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' ${API}`;
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml' };

createServer(async (req, res) => {
  const path = normalize(new URL(req.url, 'http://x').pathname).replace(/^(\.\.[/\\])+/, '');
  const file = join(root, path === '/' ? 'index.html' : path);
  try {
    const body = await readFile(file);
    res.writeHead(200, { 'Content-Type': types[extname(file)] ?? 'application/octet-stream', 'Content-Security-Policy': CSP });
    res.end(body);
  } catch {
    res.writeHead(404).end();
  }
}).listen(PORT, () => console.log(`csp-server on http://localhost:${PORT} — ${CSP}`));

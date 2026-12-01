// Serveur statique minimal qui sert ../dist avec une CSP stricte (test de compatibilité CSP du build).
import { createServer } from 'node:http'
import { readFile } from 'node:fs/promises'
import { extname, join, normalize } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = fileURLToPath(new URL('../dist/', import.meta.url))
const PORT = Number(process.env.PORT ?? 4176)
const API = process.env.API ?? 'http://localhost:8083'
const CSP = `default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' ${API}`
const TYPES = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.svg': 'image/svg+xml' }

createServer(async (req, res) => {
  const path = normalize(decodeURIComponent(new URL(req.url, 'http://x').pathname)).replace(/^(\.\.[/\\])+/, '')
  let file = join(ROOT, path === '/' ? 'index.html' : path)
  if (!file.startsWith(ROOT)) file = join(ROOT, 'index.html')
  const body = await readFile(file).catch(() => readFile(join(ROOT, 'index.html')))
  const type = TYPES[extname(file)] ?? 'text/html'
  res.writeHead(200, { 'Content-Type': type, 'Content-Security-Policy': CSP })
  res.end(body)
}).listen(PORT, () => console.log(`csp-server on http://localhost:${PORT} (${CSP})`))

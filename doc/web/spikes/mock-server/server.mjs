// Serveur factice commun aux spikes front-end (web et mobile).
// Il simule le minimum du futur serveur Go pour que chaque spike vise la MÊME cible :
//   GET  /ping        -> {"status":"ok"}
//   GET  /about.json  -> catalogue factice (services, actions, réactions)
//   POST /auth/login  -> pose un cookie de session httpOnly (identifiants de démo uniquement)
//   GET  /me          -> 200 si le cookie est présent, sinon 401
//   POST /auth/logout -> efface le cookie
// Aucune dépendance : `node server.mjs` (Node >= 18). Port : PORT (défaut 8080).
// CORS limité à l'origine ALLOWED_ORIGIN (défaut http://localhost:5173), avec credentials.
// Code exploratoire : ce n'est PAS le serveur du produit (qui sera écrit en Go, ADR 0001).

import { createServer } from 'node:http';
import { randomBytes } from 'node:crypto';

const PORT = Number(process.env.PORT ?? 8080);
const ALLOWED_ORIGINS = (process.env.ALLOWED_ORIGIN ?? 'http://localhost:5173,http://localhost:4173')
  .split(',');
const DEMO_USER = { username: 'demo', password: 'demo-password' };
const sessions = new Set();

const about = {
  version: '0.1.0-spike',
  server: { current_time: 0 },
  services: [
    {
      name: 'github',
      auth: 'oauth2',
      actions: [{ name: 'issue_opened', description: 'Une issue est ouverte sur un dépôt suivi' }],
      reactions: [{ name: 'create_comment', description: 'Commente une issue' }],
    },
    {
      name: 'timer',
      auth: 'none',
      actions: [{ name: 'every_day_at', description: 'Chaque jour à une heure donnée' }],
      reactions: [],
    },
  ],
};

function send(res, req, status, body, headers = {}) {
  const origin = req.headers.origin;
  const cors = ALLOWED_ORIGINS.includes(origin)
    ? {
        'Access-Control-Allow-Origin': origin,
        'Access-Control-Allow-Credentials': 'true',
        'Access-Control-Allow-Headers': 'Content-Type',
        'Access-Control-Allow-Methods': 'GET,POST,OPTIONS',
        Vary: 'Origin',
      }
    : {};
  res.writeHead(status, { 'Content-Type': 'application/json', ...cors, ...headers });
  res.end(body === undefined ? '' : JSON.stringify(body));
}

function readJson(req) {
  return new Promise((resolve) => {
    let raw = '';
    req.on('data', (c) => {
      raw += c;
      if (raw.length > 10_000) req.destroy();
    });
    req.on('end', () => {
      try {
        resolve(JSON.parse(raw || '{}'));
      } catch {
        resolve(null);
      }
    });
  });
}

function sessionOf(req) {
  const m = /(?:^|;\s*)sid=([a-f0-9]+)/.exec(req.headers.cookie ?? '');
  return m && sessions.has(m[1]) ? m[1] : null;
}

createServer(async (req, res) => {
  const url = new URL(req.url, 'http://localhost');
  if (req.method === 'OPTIONS') return send(res, req, 204);
  if (req.method === 'GET' && url.pathname === '/ping') return send(res, req, 200, { status: 'ok' });
  if (req.method === 'GET' && url.pathname === '/about.json') {
    about.server.current_time = Math.floor(Date.now() / 1000);
    return send(res, req, 200, about);
  }
  if (req.method === 'POST' && url.pathname === '/auth/login') {
    const body = await readJson(req);
    if (!body || body.username !== DEMO_USER.username || body.password !== DEMO_USER.password) {
      return send(res, req, 401, { error: 'invalid_credentials' });
    }
    const sid = randomBytes(16).toString('hex');
    sessions.add(sid);
    return send(res, req, 200, { username: DEMO_USER.username }, {
      'Set-Cookie': `sid=${sid}; HttpOnly; SameSite=Lax; Path=/; Max-Age=900`,
    });
  }
  if (req.method === 'GET' && url.pathname === '/me') {
    return sessionOf(req)
      ? send(res, req, 200, { username: DEMO_USER.username })
      : send(res, req, 401, { error: 'unauthenticated' });
  }
  if (req.method === 'POST' && url.pathname === '/auth/logout') {
    const sid = sessionOf(req);
    if (sid) sessions.delete(sid);
    return send(res, req, 204, undefined, { 'Set-Cookie': 'sid=; HttpOnly; Path=/; Max-Age=0' });
  }
  send(res, req, 404, { error: 'not_found' });
}).listen(PORT, () => console.log(`mock-server on http://localhost:${PORT}`));

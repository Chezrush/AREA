import { API } from '../../lib/i18n';
// BFF : proxy pur vers le serveur Go, relaie le Set-Cookie httpOnly. Aucune logique métier.
export async function POST(req: Request) {
  const r = await fetch(`${API}/auth/login`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: await req.text() });
  const headers = new Headers({ 'Content-Type': 'application/json' });
  const setCookie = r.headers.get('set-cookie');
  if (setCookie) headers.set('Set-Cookie', setCookie);
  return new Response(await r.text(), { status: r.status, headers });
}

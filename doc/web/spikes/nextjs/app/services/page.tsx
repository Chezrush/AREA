import { cookies } from 'next/headers';
import { redirect } from 'next/navigation';
import { API, dict, getLang } from '../lib/i18n';
import LangSelect from '../LangSelect';
type About = { services: { name: string; actions: { name: string; description: string }[]; reactions: { name: string; description: string }[] }[] };
export const dynamic = 'force-dynamic';
export default async function Services() {
  const lang = await getLang(); const t = dict[lang];
  const sid = (await cookies()).get('sid')?.value;
  const me = await fetch(`${API}/me`, { headers: { Cookie: `sid=${sid ?? ''}` }, cache: 'no-store' });
  if (!me.ok) redirect('/');
  const about: About = await (await fetch(`${API}/about.json`, { cache: 'no-store' })).json();
  return (<><h1>AREA</h1><LangSelect lang={lang} label={t.lang} /><h2>{t.services}</h2>
    <p data-testid="xss">{'<img src=x onerror=alert(1)>'}</p>
    {about.services.map((s) => (<section key={s.name}><h3>{s.name}</h3>
      <h4>{t.actions}</h4><ul>{s.actions.map((a) => <li key={a.name}>{a.name} : {a.description}</li>)}</ul>
      <h4>{t.reactions}</h4><ul>{s.reactions.map((a) => <li key={a.name}>{a.name} : {a.description}</li>)}</ul>
    </section>))}</>);
}

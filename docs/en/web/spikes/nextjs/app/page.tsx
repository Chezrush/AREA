import { dict, getLang } from './lib/i18n';
import LoginForm from './LoginForm';
import LangSelect from './LangSelect';
export default async function Page() {
  const lang = await getLang(); const t = dict[lang];
  return (<><h1>AREA</h1><LangSelect lang={lang} label={t.lang} /><h2>{t.title}</h2><LoginForm t={t} /></>);
}

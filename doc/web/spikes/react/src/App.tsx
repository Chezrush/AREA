import { useEffect, useId, useState, type FormEvent } from 'react';
import { useTranslation } from 'react-i18next';
import { fetchAbout, getApiUrl, login, logout, setApiUrl, type About } from './api';
import fixture from './xss-fixture.json';

function LanguageSelect() {
  const { t, i18n } = useTranslation();
  const id = useId();
  return (
    <p>
      <label htmlFor={id}>{t('language')}</label>{' '}
      <select id={id} value={i18n.resolvedLanguage} onChange={(e) => void i18n.changeLanguage(e.target.value)}>
        <option value="fr" lang="fr">Français</option>
        <option value="en" lang="en">English</option>
      </select>
    </p>
  );
}

function ServerUrl() {
  const { t } = useTranslation();
  const [url, setUrl] = useState(getApiUrl());
  const [saved, setSaved] = useState<string | null>(null);
  const id = useId();
  return (
    <form onSubmit={(e) => { e.preventDefault(); setApiUrl(url); setSaved(url); }}>
      <fieldset>
        <legend>{t('server.legend')}</legend>
        <label htmlFor={id}>{t('server.label')}</label>{' '}
        <input id={id} type="url" value={url} onChange={(e) => setUrl(e.target.value)} required />{' '}
        <button type="submit">{t('server.save')}</button>
        <p role="status">{saved && t('server.saved', { url: saved })}</p>
      </fieldset>
    </form>
  );
}

function LoginForm({ onLogged }: { onLogged: (name: string) => void }) {
  const { t } = useTranslation();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<'invalid' | 'network' | null>(null);
  const errId = useId();
  async function submit(e: FormEvent) {
    e.preventDefault();
    try {
      const r = await login(username, password);
      if (r === 'ok') onLogged(username); else setError('invalid');
    } catch { setError('network'); }
  }
  const describedBy = error ? errId : undefined;
  return (
    <section aria-labelledby="login-title">
      <h2 id="login-title">{t('login.title')}</h2>
      <form onSubmit={submit} noValidate>
        <p>
          <label htmlFor="username">{t('login.username')}</label>
          <input id="username" name="username" autoComplete="username" value={username}
            onChange={(e) => setUsername(e.target.value)} aria-invalid={!!error} aria-describedby={describedBy} />
        </p>
        <p>
          <label htmlFor="password">{t('login.password')}</label>
          <input id="password" name="password" type="password" autoComplete="current-password" value={password}
            onChange={(e) => setPassword(e.target.value)} aria-invalid={!!error} aria-describedby={describedBy} />
        </p>
        {error && <p id={errId} className="error" role="alert">{t(`login.${error}`)}</p>}
        <button type="submit">{t('login.submit')}</button>
      </form>
    </section>
  );
}

function ServiceList({ user, onLogout }: { user: string; onLogout: () => void }) {
  const { t } = useTranslation();
  const [about, setAbout] = useState<About | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => { fetchAbout().then(setAbout).catch(() => setFailed(true)); }, []);
  return (
    <section aria-labelledby="services-title">
      <h2 id="services-title">{t('services.title')}</h2>
      <p>{t('services.welcome', { name: user })}{' '}
        <button type="button" onClick={() => void logout().finally(onLogout)}>{t('services.logout')}</button>
      </p>
      {failed && <p className="error" role="alert">{t('services.error')}</p>}
      {!about && !failed && <p role="status">{t('services.loading')}</p>}
      {about && (
        <ul className="services">
          {about.services.map((s) => (
            <li key={s.name}>
              <h3>{s.name}</h3>
              <p>{t('services.auth', { auth: s.auth })}</p>
              <h4>{t('services.actions')}</h4>
              {s.actions.length ? <ul>{s.actions.map((a) => <li key={a.name}><code>{a.name}</code> — {a.description}</li>)}</ul> : <p>{t('services.none')}</p>}
              <h4>{t('services.reactions')}</h4>
              {s.reactions.length ? <ul>{s.reactions.map((r) => <li key={r.name}><code>{r.name}</code> — {r.description}</li>)}</ul> : <p>{t('services.none')}</p>}
            </li>
          ))}
        </ul>
      )}
      <h3>{t('xss.title')}</h3>
      <p>{t('xss.intro')}</p>
      <p data-testid="xss">{fixture.description}</p>
    </section>
  );
}

export default function App() {
  const { t } = useTranslation();
  const [user, setUser] = useState<string | null>(null);
  return (
    <>
      <header><h1>{t('appTitle')}</h1><LanguageSelect /></header>
      <main>
        {user ? <ServiceList user={user} onLogout={() => setUser(null)} /> : <LoginForm onLogged={setUser} />}
      </main>
      <footer><ServerUrl /></footer>
    </>
  );
}

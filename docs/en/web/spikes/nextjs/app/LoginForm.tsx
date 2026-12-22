'use client';
import { useState } from 'react';
import { useRouter } from 'next/navigation';
type T = { user: string; pass: string; submit: string; bad: string };
export default function LoginForm({ t }: { t: T }) {
  const [err, setErr] = useState(false);
  const router = useRouter();
  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const r = await fetch('/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username: f.get('username'), password: f.get('password') }) });
    if (r.ok) router.push('/services'); else setErr(true);
  }
  return (<form onSubmit={onSubmit} noValidate>
    <label htmlFor="u">{t.user}</label>
    <input id="u" name="username" autoComplete="username" aria-invalid={err} aria-describedby={err ? 'err' : undefined} />
    <label htmlFor="p">{t.pass}</label>
    <input id="p" name="password" type="password" autoComplete="current-password" aria-invalid={err} aria-describedby={err ? 'err' : undefined} />
    {err && <p id="err" role="alert">{t.bad}</p>}
    <button type="submit">{t.submit}</button>
  </form>);
}

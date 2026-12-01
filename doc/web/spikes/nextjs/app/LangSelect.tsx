'use client';
import { useRouter } from 'next/navigation';
export default function LangSelect({ lang, label }: { lang: string; label: string }) {
  const router = useRouter();
  return (<label>{label}{' '}
    <select value={lang} onChange={(e) => { document.cookie = `lang=${e.target.value}; Path=/; SameSite=Lax`; router.refresh(); }}>
      <option value="fr">Français</option><option value="en">English</option>
    </select></label>);
}

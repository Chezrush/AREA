import { cookies } from 'next/headers';
// Dictionnaire simple (pas de next-intl) : langue lue dans le cookie `lang`, côté serveur.
export const dict = {
  fr: { title: 'Connexion', user: 'Identifiant', pass: 'Mot de passe', submit: 'Se connecter', bad: 'Identifiant ou mot de passe incorrect. Vérifiez la saisie.', services: 'Services disponibles', actions: 'Actions', reactions: 'Réactions', lang: 'Langue' },
  en: { title: 'Sign in', user: 'Username', pass: 'Password', submit: 'Sign in', bad: 'Wrong username or password. Check your input.', services: 'Available services', actions: 'Actions', reactions: 'Reactions', lang: 'Language' },
};
export type Lang = keyof typeof dict;
export async function getLang(): Promise<Lang> {
  return (await cookies()).get('lang')?.value === 'en' ? 'en' : 'fr';
}
export const API = process.env.AREA_API_URL ?? 'http://localhost:8084';

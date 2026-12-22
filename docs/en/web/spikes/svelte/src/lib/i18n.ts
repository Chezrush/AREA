// i18n via svelte-i18n (stores Svelte, messages ICU). Langue mémorisée en localStorage (préférence, pas un secret).
import { addMessages, init, locale } from 'svelte-i18n'
import fr from '../locales/fr.json'
import en from '../locales/en.json'

export const LOCALES = ['fr', 'en'] as const
const KEY = 'area.locale'

addMessages('fr', fr)
addMessages('en', en)

function stored(): string | null {
  try {
    return localStorage.getItem(KEY)
  } catch {
    return null
  }
}

init({ fallbackLocale: 'fr', initialLocale: stored() ?? (navigator.language.startsWith('en') ? 'en' : 'fr') })

locale.subscribe((l) => {
  if (!l) return
  document.documentElement.lang = l
  try {
    localStorage.setItem(KEY, l)
  } catch {
    /* stockage indisponible : on garde la langue en mémoire */
  }
})

// Mesure : axe-core (connexion + liste), échappement XSS, violations CSP en console.
// Usage : BASE=http://localhost:4176 API=http://localhost:8083 node measure.mjs
import { chromium } from 'playwright'
import { AxeBuilder } from '@axe-core/playwright'

const BASE = process.env.BASE ?? 'http://localhost:4176'
const API = process.env.API ?? 'http://localhost:8083'

const byImpact = (violations) =>
  violations.reduce((acc, v) => ({ ...acc, [v.impact]: (acc[v.impact] ?? 0) + 1 }), {})

const browser = await chromium.launch()
const context = await browser.newContext()
const page = await context.newPage()
const consoleMsgs = []
let dialog = false
page.on('console', (m) => consoleMsgs.push(`${m.type()}: ${m.text()}`))
page.on('pageerror', (e) => consoleMsgs.push(`pageerror: ${e.message}`))
page.on('dialog', async (d) => { dialog = true; await d.dismiss() })

await page.goto(BASE)
await page.locator('h1').waitFor()
console.log('URL serveur affichée au chargement :', await page.locator('#api-url').inputValue())
await page.fill('#api-url', API)
await page.click('form:has(#api-url) button')

const loginAxe = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
console.log('axe connexion :', loginAxe.violations.length, byImpact(loginAxe.violations), loginAxe.violations.map((v) => v.id))

// Erreur liée au champ
await page.fill('#username', 'demo')
await page.fill('#password', 'wrong')
await page.click('form:has(#username) button')
await page.locator('#form-error').waitFor()
console.log('aria-describedby #password après échec :', await page.getAttribute('#password', 'aria-describedby'))
const errAxe = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
console.log('axe connexion (erreur affichée) :', errAxe.violations.length, byImpact(errAxe.violations), errAxe.violations.map((v) => v.id))

// Changement de langue
await page.selectOption('#lang', 'en')
console.log('h1 en anglais :', await page.locator('h1').textContent(), '| html lang =', await page.getAttribute('html', 'lang'))

await page.fill('#password', 'demo-password')
await page.click('form:has(#username) button')
await page.locator('li h2').first().waitFor()
console.log('services listés :', await page.locator('li h2').allTextContents())
const listAxe = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
console.log('axe liste :', listAxe.violations.length, byImpact(listAxe.violations), listAxe.violations.map((v) => v.id))

const xssText = await page.locator('#xss-output').textContent()
const xssImgs = await page.locator('#xss-output img').count()
console.log('XSS texte rendu :', JSON.stringify(xssText), '| <img> injectées :', xssImgs, '| alert déclenchée :', dialog)

const cookies = await page.context().cookies(API)
const ls = await page.evaluate(() => JSON.stringify(localStorage))
console.log('cookie sid httpOnly :', cookies.map((c) => `${c.name} httpOnly=${c.httpOnly}`), '| localStorage :', ls)

const csp = consoleMsgs.filter((m) => /Content Security Policy|CSP/i.test(m))
console.log('messages console :', consoleMsgs.length, '| dont CSP :', csp.length)
for (const m of consoleMsgs) console.log('  ', m)
await browser.close()

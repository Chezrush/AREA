// Mesures : axe-core (page de connexion, page liste), violations CSP, échappement XSS, bascule de langue.
// Usage : BASE=http://localhost:4175 node check.mjs
import { chromium } from 'playwright';
import { AxeBuilder } from '@axe-core/playwright';

const BASE = process.env.BASE ?? 'http://localhost:4175';
const byImpact = (v) => v.reduce((acc, x) => ({ ...acc, [x.impact]: (acc[x.impact] ?? 0) + 1 }), {});
const axe = async (page, label) => {
  const r = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'best-practice']).analyze();
  console.log(`axe [${label}] violations=${r.violations.length}`, JSON.stringify(byImpact(r.violations)));
  for (const v of r.violations) console.log(`  - ${v.impact} ${v.id}: ${v.nodes.length} nœud(s)`);
};

const browser = await chromium.launch();
const context = await browser.newContext({ locale: 'fr-FR' });
const page = await context.newPage();
const consoleMsgs = [];
let dialogs = 0;
page.on('console', (m) => consoleMsgs.push(`${m.type()}: ${m.text()}`));
page.on('pageerror', (e) => consoleMsgs.push(`pageerror: ${e.message}`));
page.on('dialog', async (d) => { dialogs++; await d.dismiss(); });
await page.addInitScript(() => {
  window.__csp = [];
  document.addEventListener('securitypolicyviolation', (e) => window.__csp.push(`${e.violatedDirective} ${e.blockedURI}`));
});

await page.goto(BASE);
await page.getByRole('heading', { level: 1 }).waitFor();
await axe(page, 'connexion');

// Erreur liée au champ
await page.getByRole('button', { name: 'Se connecter' }).click();
const desc = await page.getByLabel('Identifiant').getAttribute('aria-describedby');
console.log(`aria-describedby après envoi vide : ${desc}`);
await axe(page, 'connexion avec erreurs');

// XSS
const xssText = await page.getByTestId('xss').textContent();
const imgCount = await page.locator('img').count();
console.log(`XSS : texte="${xssText}" img_dans_DOM=${imgCount} dialogues=${dialogs}`);

// Langue
await page.getByLabel('Langue').selectOption('en');
console.log(`Langue en : h1="${await page.getByRole('heading', { level: 1 }).textContent()}" html[lang]=${await page.getAttribute('html', 'lang')}`);
await page.getByLabel('Language').selectOption('fr');

// Connexion
await page.getByLabel('Identifiant').fill('demo');
await page.getByLabel('Mot de passe').fill('demo-password');
await page.getByRole('button', { name: 'Se connecter' }).click();
await page.getByRole('heading', { name: 'github' }).waitFor();
const ls = await page.evaluate(() => JSON.stringify(Object.keys(localStorage)));
const jsCookie = await page.evaluate(() => document.cookie);
console.log(`Après login : clés localStorage=${ls} document.cookie="${jsCookie}"`);
await axe(page, 'liste des services');

console.log(`Violations CSP : ${JSON.stringify(await page.evaluate(() => window.__csp))}`);
console.log(`Console : ${JSON.stringify(consoleMsgs)}`);
await browser.close();

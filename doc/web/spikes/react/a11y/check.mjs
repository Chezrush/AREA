// Usage : BASE_URL=http://localhost:4174 node check.mjs
// Lance axe-core (WCAG 2.0/2.1/2.2 A+AA) sur la connexion puis la liste, vérifie l'échappement XSS
// et relève les messages console (dont les violations CSP).
import { chromium } from 'playwright';
import { AxeBuilder } from '@axe-core/playwright';

const BASE = process.env.BASE_URL ?? 'http://localhost:4174';
const browser = await chromium.launch();
const context = await browser.newContext();
const page = await context.newPage();
const consoleMsgs = [];
page.on('console', (m) => consoleMsgs.push(`${m.type()}: ${m.text()}`));
page.on('pageerror', (e) => consoleMsgs.push(`pageerror: ${e.message}`));
let dialog = false;
page.on('dialog', async (d) => { dialog = true; await d.dismiss(); });

const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'];
const summary = (r) => {
  const by = {};
  for (const v of r.violations) by[v.impact] = (by[v.impact] ?? 0) + v.nodes.length;
  return { rules: r.violations.map((v) => v.id), nodesByImpact: by };
};

await page.goto(BASE);
await page.getByLabel(/Identifiant|Username/).waitFor();
console.log('login:', JSON.stringify(summary(await new AxeBuilder({ page }).withTags(tags).analyze())));

// Erreur liée au champ
await page.getByLabel(/Identifiant|Username/).fill('demo');
await page.getByLabel(/Mot de passe|Password/).fill('wrong');
await page.getByRole('button', { name: /Se connecter|Sign in/ }).click();
await page.getByRole('alert').waitFor();
const described = await page.getByLabel(/Identifiant|Username/).getAttribute('aria-describedby');
console.log('login-error: aria-describedby ->', described, '| axe:', JSON.stringify(summary(await new AxeBuilder({ page }).withTags(tags).analyze())));

await page.getByLabel(/Mot de passe|Password/).fill('demo-password');
await page.getByRole('button', { name: /Se connecter|Sign in/ }).click();
await page.getByRole('heading', { level: 3, name: 'github' }).waitFor();
console.log('list:', JSON.stringify(summary(await new AxeBuilder({ page }).withTags(tags).analyze())));

const xssText = await page.getByTestId('xss').textContent();
const imgCount = await page.locator('[data-testid="xss"] img').count();
console.log('xss: text =', JSON.stringify(xssText), '| <img> injectés =', imgCount, '| alert déclenchée =', dialog);

await page.getByLabel(/Langue|Language/).selectOption('en');
console.log('i18n: h2 en =', await page.getByRole('heading', { level: 2 }).textContent(), '| html lang =', await page.evaluate(() => document.documentElement.lang));

const cookies = await page.context().cookies();
const ls = await page.evaluate(() => JSON.stringify(localStorage));
console.log('session: cookie sid httpOnly =', cookies.find((c) => c.name === 'sid')?.httpOnly, '| localStorage =', ls);
console.log('console:', JSON.stringify(consoleMsgs));
await browser.close();

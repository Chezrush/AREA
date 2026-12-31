import AxeBuilder from '@axe-core/playwright';
import { expect, type Page, test } from '@playwright/test';
import { answerApi } from './server';

interface PageToCheck {
  path: string;
  en: string;
  fr: string;
  isPublic?: boolean;
  /** Opens the parts of the page that are closed at first. */
  open?: (page: Page) => Promise<void>;
}

const pages: PageToCheck[] = [
  { path: '/login', en: 'Log in', fr: 'Se connecter', isPublic: true },
  { path: '/register', en: 'Create an account', fr: 'Créer un compte', isPublic: true },
  {
    path: '/confirm-email#token=t',
    en: 'Confirm your account',
    fr: 'Confirmez votre compte',
    isPublic: true,
  },
  {
    path: '/forgot-password',
    en: 'New password',
    fr: 'Nouveau mot de passe',
    isPublic: true,
  },
  {
    path: '/reset-password#token=t',
    en: 'Choose a new password',
    fr: 'Choisir un nouveau mot de passe',
    isPublic: true,
  },
  { path: '/activity', en: 'Activity', fr: 'Activité', open: showActivity },
  { path: '/settings/security', en: 'Security', fr: 'Sécurité', open: showPasskeys },
  { path: '/services', en: 'Services', fr: 'Services', open: showConnection },
  { path: '/workflows', en: 'My workflows', fr: 'Mes workflows', open: showWorkflows },
  { path: '/workflows/new', en: 'New workflow', fr: 'Nouveau workflow', open: fillBuilder },
  {
    path: '/workflows/w1/runs',
    en: 'History: Rainy days',
    fr: 'Historique : Rainy days',
    open: openRun,
  },
];

async function showPasskeys(page: Page) {
  await expect(page.getByRole('button', { name: /Laptop/ }).first()).toBeVisible();
}

async function showConnection(page: Page) {
  await expect(page.getByRole('button', { name: 'Reconnect Lamp' })).toBeVisible();
}

async function showActivity(page: Page) {
  await expect(page.getByRole('link', { name: 'Rainy days' })).toBeVisible();
}

async function showWorkflows(page: Page) {
  await expect(page.getByRole('switch')).toHaveCount(2);
}

/** Every kind of field: a trigger, a condition, then a reaction with a parameter in a branch. */
async function fillBuilder(page: Page) {
  const choose = async (step: string, field: RegExp, option: string) => {
    await page.getByRole('region', { name: step, exact: true }).getByLabel(field).click();
    await page.getByRole('option', { name: option }).click();
  };
  await choose('Trigger', /When this happens/, 'It starts to rain');
  await page.getByRole('button', { name: 'Add a condition' }).click();
  await page.getByRole('button', { name: /^Add a reaction first: If yes/ }).click();
  await choose('If yes: reaction 1', /Do this/, 'Light the lamp');
  await expect(page.getByRole('textbox', { name: 'Colour' })).toBeVisible();
}

async function openRun(page: Page) {
  await page.getByRole('button', { name: /^Failed/ }).click();
  await expect(page.getByText('3 attempts')).toBeVisible();
}

async function expectPage(page: Page, lang: string, title: string) {
  await expect(page.getByRole('heading', { level: 1, name: title, exact: true })).toBeVisible();
  await expect(page).toHaveTitle(`${title} · AREA`);
  await expect(page.locator('html')).toHaveAttribute('lang', lang);
}

/** Text that is fading in has a lower contrast than the one people read. */
async function waitForAnimations(page: Page) {
  await page.waitForFunction(() =>
    document
      .getAnimations()
      .every(
        ({ playState, effect }) =>
          playState !== 'running' || effect?.getComputedTiming().endTime === Infinity,
      ),
  );
}

async function expectAccessible(page: Page) {
  await waitForAnimations(page);
  const { violations } = await new AxeBuilder({ page }).analyze();
  const blocking = violations
    .filter(({ impact }) => impact === 'serious' || impact === 'critical')
    .map(({ id, help, nodes }) => ({ id, help, targets: nodes.map(({ target }) => target) }));
  expect(blocking).toEqual([]);
}

/** A visitor has the language list in the header, a user has it in the account panel. */
async function switchToFrench(page: Page, isPublic: boolean) {
  if (!isPublic) await page.getByRole('button', { name: /^Account/ }).click();
  await page.getByRole('button', { name: /Language/ }).click();
  await page.getByRole('option', { name: 'Français' }).click();
  if (!isPublic) await page.keyboard.press('Escape');
}

for (const { path, en, fr, isPublic = false, open } of pages) {
  test(`${path} is accessible in English and in French, in both themes`, async ({ page }) => {
    await answerApi(page, !isPublic);
    await page.goto(path);
    await open?.(page);
    await expectPage(page, 'en', en);
    await expectAccessible(page);
    await page.emulateMedia({ colorScheme: 'dark' });
    await expectAccessible(page);
    await page.emulateMedia({ colorScheme: 'light' });

    await switchToFrench(page, isPublic);
    await expectPage(page, 'fr', fr);
    await page.emulateMedia({ colorScheme: 'dark' });
    await expectAccessible(page);
  });
}

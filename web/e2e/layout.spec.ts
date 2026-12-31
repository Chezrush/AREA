import { expect, type Page, test } from '@playwright/test';
import { about } from '../src/test/fixtures';
import { answerApi } from './server';

const text = (en: string) => ({ en, fr: en });
const outputs = Object.fromEntries(
  Array.from({ length: 12 }, (_, index) => [`output_${index}`, 'string']),
);
const params = {
  type: 'object',
  required: ['message'],
  properties: { message: { type: 'string', label: text('Message') } },
};
/** A catalogue long enough to be higher than a low window. */
const services = ['one', 'two', 'three', 'four'].map((id) => ({
  id,
  name: text(`Service ${id}`),
  auth: { type: 'none' },
  actions: [1, 2, 3, 4].map((n) => ({
    id: `event_${n}`,
    description: text(`Event ${id} ${n}`),
    params: { type: 'object', properties: {} },
    outputs,
  })),
  reactions: [{ id: 'send', description: text(`Send ${id}`), params, outputs: {} }],
}));

async function expectInWindow(page: Page, role: 'listbox' | 'menu') {
  const box = await page.getByRole(role).locator('xpath=..').boundingBox();
  expect(box?.y).toBeGreaterThanOrEqual(0);
  expect((box?.y ?? 0) + (box?.height ?? 0)).toBeLessThanOrEqual(page.viewportSize()?.height ?? 0);
}

test('a long list stays in a low window, and one click only opens it', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 520 });
  await answerApi(page, true);
  const catalogue = await about(services)().json();
  await page.route('**/api/about.json', (route) => route.fulfill({ json: catalogue }));
  await page.goto('/workflows/new');

  const trigger = page.getByLabel(/When this happens/);
  await trigger.click();
  await expectInWindow(page, 'listbox');
  await page.getByRole('option', { name: 'Event four 4' }).click();
  await expect(trigger).toContainText('Service four · Event four 4');

  await page.getByLabel(/Do this/).click();
  await expectInWindow(page, 'listbox');
  await page.getByRole('option', { name: 'Send two' }).click();

  const field = page.getByRole('textbox', { name: 'Message' });
  await page.getByRole('button', { name: /^Insert data/ }).click();
  await expectInWindow(page, 'menu');
  await expect(field).toHaveValue('');
  await page.getByRole('menuitem', { name: 'output_11' }).click();
  await expect(field).toHaveValue('{{ trigger.output_11 }}');
});

const paths = [
  '/activity',
  '/settings/security',
  '/services',
  '/workflows',
  '/workflows/new',
  '/workflows/w1/runs',
];
for (const [isLoggedIn, path] of [
  ...[
    '/login',
    '/register',
    '/confirm-email#token=t',
    '/forgot-password',
    '/reset-password#token=t',
  ].map((path) => [false, path] as const),
  ...paths.map((path) => [true, path] as const),
]) {
  for (const locale of ['en', 'fr']) {
    test(`${path} fits a screen of 320 px in ${locale}`, async ({ browser }) => {
      const context = await browser.newContext({ locale, viewport: { width: 320, height: 640 } });
      const page = await context.newPage();
      await answerApi(page, isLoggedIn);
      await page.goto(path);
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
      await page.waitForLoadState('networkidle');
      const width = await page.evaluate(() => document.documentElement.scrollWidth);
      expect(width).toBe(320);
      await context.close();
    });
  }
}

test('the bars leave the page free on a very low window', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 300 });
  await answerApi(page, true);
  await page.goto('/services');
  const title = page.getByRole('heading', { level: 1 });
  await expect(title).toBeVisible();

  // Nothing is drawn over the title, and the bars scroll away with the page.
  await title.click();
  await page.getByRole('button', { name: 'Reconnect Lamp' }).scrollIntoViewIfNeeded();
  await expect(page.getByRole('navigation', { name: 'Main navigation' })).not.toBeInViewport();
});

import { expect, test } from '@playwright/test';
import { answerApi } from './server';

const paths = ['/activity', '/services', '/workflows', '/workflows/new', '/workflows/w1/runs'];
for (const [isLoggedIn, path] of [
  ...['/login', '/register', '/confirm-email#token=t'].map((path) => [false, path] as const),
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

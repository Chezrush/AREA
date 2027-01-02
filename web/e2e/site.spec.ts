import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { answerApi } from './server';

/** The public pages: the sitemap, which the build writes, lists them all. */
async function addresses(read: (path: string) => Promise<string>) {
  const sitemap = await read('/sitemap.xml');
  return [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map(([, address = '']) => address);
}

test.describe('without JavaScript', () => {
  test.use({ javaScriptEnabled: false });

  test('the home page reads and leads to its translation and to the account pages', async ({
    page,
  }) => {
    await page.goto('/');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Your services, linked.');
    await expect(page.getByRole('link', { name: 'Create an account' }).first()).toHaveAttribute(
      'href',
      '/register',
    );

    await page.getByRole('link', { name: 'Français' }).click();
    await expect(page).toHaveURL('/fr');
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Tes services, reliés.');
  });
});

test('every public page is accessible, in both themes and on a phone', async ({
  page,
  request,
}) => {
  const list = await addresses(async (path) => (await request.get(path)).text());
  expect(list.length).toBeGreaterThan(1);
  for (const address of list) {
    for (const colorScheme of ['light', 'dark'] as const) {
      for (const width of [1280, 320]) {
        await page.setViewportSize({ width, height: 800 });
        await page.emulateMedia({ colorScheme });
        await page.goto(address);
        const { violations } = await new AxeBuilder({ page }).analyze();
        const found = violations.map(({ id, nodes }) => [id, nodes.map(({ target }) => target)]);
        expect(found, `${address} ${colorScheme} ${width}`).toEqual([]);
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        );
        expect(overflow, `${address} ${width}`).toBeLessThanOrEqual(0);
      }
    }
  }
});

const homes = [
  { locale: 'en-GB', url: '/', title: 'Your services, linked.' },
  { locale: 'fr-FR', url: '/fr', title: 'Tes services, reliés.' },
];
for (const { locale, url, title } of homes) {
  test.describe(`a visitor in ${locale}`, () => {
    test.use({ locale });

    test('goes back to the home page in their language', async ({ page }) => {
      await answerApi(page, false);
      const heading = page.getByRole('heading', { level: 1 });
      for (const path of ['/login', '/does-not-exist']) {
        await page.goto(path);
        const link = page.locator(`a[href="${url}"]`).first();
        await link.click();
        await expect(page).toHaveURL(url);
        await expect(heading).toHaveText(title);
      }
    });
  });
}

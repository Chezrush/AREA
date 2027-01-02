import AxeBuilder from '@axe-core/playwright';
import { expect, type Locator, test } from '@playwright/test';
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

    // It needs the script, so it is not offered.
    await expect(page.getByRole('button', { name: 'Dark theme' })).toBeHidden();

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
      for (const width of [1280, 768, 320]) {
        await page.setViewportSize({ width, height: 800 });
        await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' });
        await page.goto(address);
        // Without motion and with every answer open, so that the whole page is checked.
        await page.evaluate(() => {
          for (const question of document.querySelectorAll('details')) question.open = true;
        });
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

test('the theme that the visitor picks follows them, up to the application', async ({ page }) => {
  await answerApi(page, false);
  await page.emulateMedia({ colorScheme: 'light' });
  await page.goto('/');
  const ground = () =>
    page
      .locator('.bg-ground')
      .first()
      .evaluate((element) => getComputedStyle(element).backgroundColor);
  const light = await ground();

  const button = page.getByRole('button', { name: 'Dark theme' });
  await expect(button).toHaveAttribute('aria-pressed', 'false');
  await button.click();
  await expect(button).toHaveAttribute('aria-pressed', 'true');
  const dark = await ground();
  expect(dark).not.toBe(light);

  await page.getByRole('link', { name: 'Français' }).click();
  await expect(page.getByRole('button', { name: 'Thème sombre' })).toHaveAttribute(
    'aria-pressed',
    'true',
  );
  expect(await ground()).toBe(dark);

  await page.getByRole('link', { name: 'Se connecter' }).first().click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
});

test('the example runs with the scroll, and is whole without motion', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  const message = page.locator('.site-beat').nth(2);
  await page.goto('/');
  await expect(message).toHaveCSS('opacity', '0');
  await page.evaluate(() => scrollTo({ top: innerHeight * 2.85, behavior: 'instant' }));
  await expect(message).toHaveCSS('opacity', '1');
  await expect(message).toBeInViewport({ ratio: 1 });

  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto('/');
  await expect(message).toHaveCSS('opacity', '1');
});

test('the workflow is built in a loop, which can be paused', async ({ page }) => {
  await page.goto('/');
  const last = page.locator('.site-step').last();
  const animations = () =>
    page.locator('.site-loop').evaluate((loop) =>
      loop
        .getAnimations({ subtree: true })
        .filter((animation) => animation.effect?.getTiming().iterations === Infinity)
        .map((animation) => ({
          state: animation.playState,
          moves: (animation.effect as KeyframeEffect)
            .getKeyframes()
            .flatMap(({ offset, computedOffset, easing, composite, ...moves }) =>
              Object.keys(moves),
            ),
        })),
    );

  // It waits for the visitor, longer than a whole turn.
  await page.waitForTimeout(6000);
  expect(await animations()).toHaveLength(0);
  await expect(last).toHaveCSS('opacity', '0');

  // Then it starts at once, and the scroll does not drive it.
  await page.locator('.site-loop').scrollIntoViewIfNeeded();
  await expect(last).toHaveCSS('opacity', '1', { timeout: 2000 });

  // The compositor plays these two alone, at the rate of the screen.
  const moving = await animations();
  expect(new Set(moving.flatMap(({ moves }) => moves))).toEqual(new Set(['opacity', 'transform']));

  await page.getByLabel('Pause the animation').check();
  const paused = await animations();
  expect(paused).toHaveLength(moving.length);
  expect(paused.every(({ state }) => state === 'paused')).toBe(true);

  // Away and back, it is still the same image.
  const image = () => last.evaluate((step) => getComputedStyle(step).opacity);
  const before = await image();
  await page.evaluate(() => scrollTo({ top: 0, behavior: 'instant' }));
  await page.locator('.site-loop').scrollIntoViewIfNeeded();
  expect(await image()).toBe(before);

  // The other checks of accessibility run without motion, where it is hidden.
  const { violations } = await new AxeBuilder({ page }).include('.site-loop').analyze();
  expect(violations).toEqual([]);

  // Back from another page, the browser does not tick the box again, on a loop that has not started.
  await page.goto('/fr');
  await page.goBack();
  await expect(page.getByLabel('Pause the animation')).not.toBeChecked();

  // Nobody sees it any more: it stops.
  await page.locator('.site-loop').scrollIntoViewIfNeeded();
  await expect.poll(async () => (await animations()).length).toBe(moving.length);
  await page.evaluate(() => scrollTo({ top: document.body.scrollHeight, behavior: 'instant' }));
  await expect.poll(async () => (await animations()).length).toBe(0);
});

test('the opening sentence plays whole, without a scroll', async ({ page }) => {
  await page.goto('/');
  const last = page.locator('.site-clause').last().locator('.site-word').last();
  // Time drives it, not the scroll.
  await expect(last).toHaveCSS('animation-name', 'site-light');
  await expect(last).toHaveCSS('animation-timeline', 'auto');
  await expect(last).toHaveCSS('opacity', '1');
});

test('the first card goes up with the first pixels of the scroll', async ({ page }) => {
  for (const [width, height] of [
    [1440, 789],
    [1920, 1080],
  ] as const) {
    await page.setViewportSize({ width, height });
    await page.goto('/');
    const top = async () => (await page.locator('.site-run').boundingBox())?.y ?? 0;
    const before = await top();
    expect(before).toBeLessThan(height);
    await page.evaluate(() => scrollTo({ top: 20, behavior: 'instant' }));
    expect(before - (await top())).toBeCloseTo(20, 0);
  }
});

test('the page grows with a large screen', async ({ page }) => {
  const sizes = [];
  for (const [width, height] of [
    [1920, 1080],
    [3840, 2160],
  ] as const) {
    await page.setViewportSize({ width, height });
    await page.goto('/');
    const title = await page.getByRole('heading', { level: 1 }).boundingBox();
    sizes.push(title?.width ?? 0);
  }
  expect((sizes[1] ?? 0) / (sizes[0] ?? 1)).toBeCloseTo(2, 1);
});

test('what holds the focus is not under a scene, and covers none', async ({ page }) => {
  const isOnTop = (target: Locator) =>
    target.evaluate((element) => {
      const { x, y, width, height } = element.getBoundingClientRect();
      return element.contains(document.elementFromPoint(x + width / 2, y + height / 2));
    });
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto('/');
  const pause = page.getByLabel('Pause the animation');
  await page.getByRole('link', { name: 'Get the Android app' }).focus();
  await page.keyboard.press('Shift+Tab');
  await expect(pause).toBeFocused();
  await expect.poll(() => isOnTop(pause)).toBe(true);

  const link = page.locator('.site-opening a');
  await page.keyboard.press('Shift+Tab');
  await expect(link).toBeFocused();
  await expect.poll(() => isOnTop(link)).toBe(true);

  // The next scene covers the opening one, which still holds the focus.
  await page.evaluate(() => scrollTo({ top: innerHeight * 1.2, behavior: 'instant' }));
  await expect(link).toBeFocused();
  await expect.poll(() => isOnTop(page.locator('.site-run .site-title'))).toBe(true);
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

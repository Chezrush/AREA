import AxeBuilder from '@axe-core/playwright';
import { expect, type Page, test } from '@playwright/test';
import { about, ada } from '../src/test/fixtures';

const expiresAt = '2027-01-13T10:05:00Z';
const userHandle = Buffer.from(ada.id).toString('base64url');
const challenge = Buffer.from('a challenge of thirty-two bytes!').toString('base64url');
const recoveryCodes = ['AAAA-BBBB-CCCC-DDDD', 'EEEE-FFFF-GGGG-HHHH'];

/** A virtual security key inside Chromium, which answers without a person. */
async function addAuthenticator(page: Page) {
  const session = await page.context().newCDPSession(page);
  await session.send('WebAuthn.enable');
  await session.send('WebAuthn.addVirtualAuthenticator', {
    options: {
      protocol: 'ctap2',
      transport: 'internal',
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
}

/**
 * Stands for the server: it keeps the passkey that the browser made and only accepts an answer of
 * that one. It does not check signatures: the tests of authkit do.
 */
async function answerAccount(page: Page) {
  const account: { isLoggedIn: boolean; passkeys: { id: string; name: string }[] } = {
    isLoggedIn: true,
    passkeys: [],
  };
  const answered: string[] = [];
  const catalogue = await about([])().json();
  const rp = { id: 'localhost', name: 'AREA' };
  const creation = {
    challenge,
    rp,
    user: { id: userHandle, name: ada.email, displayName: ada.email },
    pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
  };

  await page.route('**/api/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace('/api/', '/');
    const body = request.postDataJSON() ?? {};
    const json = (data: object, status = 200) => route.fulfill({ status, json: data });
    const passkeys = account.passkeys.map((passkey) => ({
      id: 'p1',
      name: passkey.name,
      createdAt: expiresAt,
      synced: false,
    }));

    switch (path) {
      case '/about.json':
        return json(catalogue);
      case '/v1/auth/me':
        return account.isLoggedIn
          ? json(ada)
          : json({ status: 401, code: 'auth.unauthenticated' }, 401);
      case '/v1/auth/logout':
        account.isLoggedIn = false;
        return route.fulfill({ status: 204 });
      case '/v1/auth/login':
        return json({ challenge: 'c', methods: ['passkey', 'recovery_code'], expiresAt }, 202);
      case '/v1/auth/factors':
        return json({ totp: { enabled: false }, recoveryCodes: { remaining: 2 }, passkeys });
      case '/v1/auth/factors/passkeys/options':
        return json({ publicKey: creation, expiresAt });
      case '/v1/auth/factors/passkeys':
        account.passkeys.push({ id: body.credential.id, name: body.name });
        return json(
          {
            passkey: { id: 'p1', name: body.name, createdAt: expiresAt, synced: false },
            recoveryCodes,
          },
          201,
        );
      case '/v1/auth/login/passkey-options':
        return json({
          publicKey: {
            challenge,
            rpId: rp.id,
            allowCredentials: account.passkeys.map(({ id }) => ({ type: 'public-key', id })),
          },
          expiresAt,
        });
      case '/v1/auth/login/second-step': {
        const { credential } = body;
        answered.push(credential.id);
        account.isLoggedIn = account.passkeys.some(({ id }) => id === credential.id);
        return json({ user: ada, expiresAt });
      }
      default:
        return json({ items: [] });
    }
  });
  return { account, answered };
}

test('a passkey added on the security page answers the second step', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  await addAuthenticator(page);
  const { account, answered } = await answerAccount(page);
  await page.goto('/settings/security');

  await page.getByRole('textbox', { name: /Name of the passkey/ }).fill('Phone');
  await page.keyboard.press('Enter');

  const codes = page.getByRole('alertdialog', { name: 'Your recovery codes' });
  await expect(codes).toContainText(recoveryCodes[0] as string);
  const { violations } = await new AxeBuilder({ page }).include('[role="alertdialog"]').analyze();
  expect(violations.filter(({ impact }) => impact === 'serious' || impact === 'critical')).toEqual(
    [],
  );
  await codes.getByRole('button', { name: 'I have saved them' }).click();
  await expect(page.getByRole('button', { name: 'Delete Phone' })).toBeVisible();

  await page.getByRole('button', { name: /^Account/ }).click();
  await page.getByRole('button', { name: 'Log out' }).click();
  await page.getByRole('textbox', { name: 'Email' }).fill(ada.email);
  await page.getByLabel(/^Password/).fill('a long password');
  await page.getByRole('button', { name: 'Log in' }).click();
  await page.getByRole('button', { name: 'Use my passkey' }).click();

  await expect(page.getByRole('heading', { level: 1, name: 'My workflows' })).toBeVisible();
  expect(answered).toEqual(account.passkeys.map(({ id }) => id));
});

test('a browser without WebAuthn hides the passkeys, and the code still works', async ({
  page,
}) => {
  await page.addInitScript(() => Reflect.deleteProperty(window, 'PublicKeyCredential'));
  const { account } = await answerAccount(page);
  await page.goto('/settings/security');
  await expect(page.getByText(/cannot add passkeys/)).toBeVisible();
  await expect(page.getByRole('button', { name: 'Add a passkey' })).toHaveCount(0);

  account.isLoggedIn = false;
  await page.goto('/login');
  await page.getByRole('textbox', { name: 'Email' }).fill(ada.email);
  await page.getByLabel(/^Password/).fill('a long password');
  await page.getByRole('button', { name: 'Log in' }).click();

  await expect(page.getByRole('button', { name: /passkey/i })).toHaveCount(0);
  await expect(page.getByRole('textbox', { name: 'Recovery code' })).toBeFocused();
});

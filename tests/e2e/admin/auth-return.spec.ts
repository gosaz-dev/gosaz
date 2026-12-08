import { test, expect } from './support/fixtures';
import { adminPass, adminPath, adminURL, adminUser, baseURL } from './support/env';

test.use({ storageState: { cookies: [], origins: [] } });

test.describe('authentication return and guardrails', () => {
  test('returns to the requested deep link with query params after signing in', async ({ page }) => {
    await page.goto(adminURL('/categories?page=1'));
    await expect(page).toHaveURL((url) => url.pathname === adminURL('/login'));
    await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeVisible();

    await page.getByLabel('Username', { exact: true }).fill(adminUser);
    await page.getByLabel('Password', { exact: true }).fill(adminPass);
    await page.getByRole('button', { name: 'Sign in', exact: true }).click();

    await expect(page).toHaveURL(
      (url) =>
        url.pathname === adminURL('/categories') &&
        url.searchParams.get('page') === '1',
    );
    await expect(page.getByRole('heading', { name: 'Categories' })).toBeVisible();
  });

  test('blocks protocol-relative open redirects and lands on the admin dashboard', async ({
    page,
  }) => {
    const expectedOrigin = new URL(baseURL).origin;

    await page.goto(adminURL('/login?redirect=//evil.example'));
    await expect(page.getByRole('button', { name: 'Sign in', exact: true })).toBeVisible();

    await page.getByLabel('Username', { exact: true }).fill(adminUser);
    await page.getByLabel('Password', { exact: true }).fill(adminPass);
    await page.getByRole('button', { name: 'Sign in', exact: true }).click();

    await expect(page).toHaveURL(
      (url) =>
        url.origin === expectedOrigin &&
        (url.pathname === adminURL('/') || url.pathname === adminPath),
    );
    await expect(page.getByRole('complementary', { name: 'Admin navigation' })).toBeVisible();
  });

  test('shows Invalid username or password inside an alert on wrong password', async ({ page }) => {
    await page.goto(adminURL('/login'));

    await page.getByLabel('Username', { exact: true }).fill(adminUser);
    await page.getByLabel('Password', { exact: true }).fill(`${adminPass}-wrong`);
    await page.getByRole('button', { name: 'Sign in', exact: true }).click();

    await expect(page.getByRole('alert')).toContainText('Invalid username or password');
    await expect(page).toHaveURL((url) => url.pathname === adminURL('/login'));
    expect(await page.evaluate(() => localStorage.getItem('admin_token'))).toBeNull();
  });
});

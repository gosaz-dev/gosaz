import { test, expect, openList } from './support/fixtures';
import { adminPath, adminURL, apiPath } from './support/env';

test.describe('error states and resilience', () => {
  test('renders plugin pages without load errors', async ({ adminPage: page }) => {
    await page.goto(adminURL('/plugins/reports/pages/overview'));
    await expect(page.getByRole('heading', { name: 'Reports Overview', exact: true })).toBeVisible();
    await expect(page.getByText(/Failed to load plugin page/i)).toHaveCount(0);

    await page.goto(adminURL('/plugins/reports/pages/sales'));
    await expect(page.getByRole('heading', { name: 'Sales Report', exact: true })).toBeVisible();
    await expect(page.getByText(/Failed to load plugin page/i)).toHaveCount(0);
  });

  test('shows Model not found inside the app shell within 3s and links back to dashboard', async ({
    adminPage: page,
    tag,
  }) => {
    await page.goto(adminURL(`/no-such-model-${tag}`));
    await expect(page.getByRole('heading', { name: 'Model not found', exact: true })).toBeVisible({ timeout: 3_000 });

    const sidebar = page.getByRole('complementary', { name: 'Admin navigation' });
    await expect(sidebar).toBeVisible();
    await expect(sidebar.getByRole('navigation', { name: 'Primary' })).toBeVisible();

    const backToDashboard = page.getByRole('link', { name: /Back to dashboard/i });
    await expect(backToDashboard).toBeVisible();
    await backToDashboard.click();

    await expect(page).toHaveURL(
      (url) => url.pathname === adminURL('/') || url.pathname === adminPath,
    );
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
  });

  test('shows Record not found within 3s on missing edit and view routes with a back link', async ({
    adminPage: page,
  }) => {
    for (const route of ['/categories/999999999', '/categories/999999999/view']) {
      await page.goto(adminURL(route));
      await expect(page.getByRole('heading', { name: 'Record not found', exact: true })).toBeVisible({ timeout: 3_000 });

      const backControl = page
        .getByRole('link', { name: /Back to/i })
        .or(page.getByRole('button', { name: /Back to/i }));
      await expect(backControl).toBeVisible();
      await backControl.click();
      await expect(page).toHaveURL((url) => url.pathname === adminURL('/categories'));
    }
  });

  test('shows API error message on list 500 and recovers when clicking Retry', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const seeded = await api.createCategory(tag, { name: `${tag} Recovered` });
    const listPathname = `${apiPath}/categories`;
    const isCategoriesList = (url: URL) => url.pathname === listPathname;
    const errorMessage = `database is on fire ${tag}`;

    await page.route(isCategoriesList, async (route) => {
      await route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ code: 'list_failed', message: errorMessage }),
      });
    });

    await page.goto(adminURL(`/categories?search=${encodeURIComponent(tag)}`));
    await expect(page.getByRole('alert')).toContainText(errorMessage);
    await expect(page.locator('body')).not.toContainText('Request failed with status code 500');

    const retryButton = page.getByRole('button', { name: 'Retry', exact: true });
    await expect(retryButton).toBeVisible();

    await page.unroute(isCategoriesList);
    await retryButton.click();

    await expect(page.getByTestId('pagination-status')).toBeVisible();
    await expect(page.locator('tbody')).toContainText(seeded.name);
  });

  test('shows permission error within 3s without Retry when list returns 403', async ({
    adminPage: page,
  }) => {
    const listPathname = `${apiPath}/categories`;
    const isCategoriesList = (url: URL) => url.pathname === listPathname;

    await page.route(isCategoriesList, async (route) => {
      await route.fulfill({
        status: 403,
        contentType: 'application/json',
        body: JSON.stringify({
          code: 'forbidden',
          message: 'You do not have permission to view categories.',
        }),
      });
    });

    await page.goto(adminURL('/categories'));
    const alert = page.getByRole('alert');
    await expect(alert).toBeVisible({ timeout: 3_000 });
    await expect(alert).toContainText(/permission/i, { timeout: 3_000 });
    await expect(page.getByRole('button', { name: /retry/i })).toHaveCount(0);

    await page.unroute(isCategoriesList);
  });

  test('keeps focus and value in the search input while list results update', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const target = await api.createCategory(tag, { name: `${tag} FocusTarget` });
    await openList(page, 'categories');

    const searchInput = page.getByLabel(/Search Categories/i);
    await searchInput.click();
    await expect(searchInput).toBeFocused();
    await searchInput.pressSequentially(tag);

    await expect(page).toHaveURL((url) => (url.searchParams.get('search') ?? '') === tag);
    await expect(page.getByTestId('pagination-status')).toHaveText(/ of 1$/);
    await expect(page.locator('tbody')).toContainText(target.name);

    await expect(searchInput).toBeFocused();
    await expect(searchInput).toHaveValue(tag);
    await expect(page.getByRole('status', { name: 'Loading records' })).toHaveCount(0);
  });
});

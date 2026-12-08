import { test, expect, openList, searchList, chooseOption } from './support/fixtures';
import { adminURL, apiPath } from './support/env';

test.describe('list filters and pagination clamp', () => {
  test('filters by boolean value and resets to All without sending empty query params', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const active = await api.createCategory(tag, {
      n: '-active',
      name: `${tag} Active`,
      is_active: true,
    });
    const inactive = await api.createCategory(tag, {
      n: '-inactive',
      name: `${tag} Inactive`,
      is_active: false,
    });

    await openList(page, 'categories');

    // Apply the filter before scoping by search so the unfiltered `{ search: tag }`
    // query is not already warm in React Query's cache when we reset back to "All".
    await page.getByRole('button', { name: /Add filter/i }).click();
    await chooseOption(page, 'filter-is_active', 'Yes');
    await page.getByRole('button', { name: 'Done', exact: true }).click();

    await searchList(page, tag, 1);
    await expect(page.locator('tbody')).toContainText(active.name);
    await expect(page.locator('tbody')).not.toContainText(inactive.name);

    await page.getByRole('button', { name: /Add filter/i }).click();
    const listPathname = `${apiPath}/categories`;
    const resetRequestPromise = page.waitForRequest((req) => {
      if (req.method() !== 'GET') return false;
      const url = new URL(req.url());
      return url.pathname === listPathname;
    });
    await chooseOption(page, 'filter-is_active', 'All');
    const resetRequest = await resetRequestPromise;

    const resetUrl = new URL(resetRequest.url());
    expect(resetUrl.searchParams.has('is_active'), resetRequest.url()).toBe(false);
    for (const [key, value] of resetUrl.searchParams.entries()) {
      expect(value, `query param "${key}" in ${resetRequest.url()} must not be empty`).not.toBe('');
    }

    await expect(page.getByTestId('pagination-status')).toHaveText(/ of 2$/);
    await expect(page.locator('tbody')).toContainText(active.name);
    await expect(page.locator('tbody')).toContainText(inactive.name);
  });

  test('clamps an out-of-range page parameter to the last valid page', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const first = await api.createCategory(tag, { n: '-1', name: `${tag} First` });
    const second = await api.createCategory(tag, { n: '-2', name: `${tag} Second` });

    await page.goto(adminURL(`/categories?search=${encodeURIComponent(tag)}&page=999`));

    await expect(page).toHaveURL((url) => url.searchParams.get('page') !== '999');
    await expect(page.getByTestId('pagination-status')).toHaveText(/Showing 1–2 of 2/);
    await expect(page.locator('tbody')).toContainText(first.name);
    await expect(page.locator('tbody')).toContainText(second.name);
    await expect(page.getByText('No results found')).toHaveCount(0);
  });
});

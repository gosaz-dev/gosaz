import { test, expect, openList, searchList } from './support/fixtures';

test.describe('@core bulk operations', () => {
  test('reports each skipped record when an action partially succeeds', async ({ adminPage: page, api, tag }) => {
    // Both start abandoned; the second becomes converted, which the Cart admin
    // protects from changes, so "Activate Carts" can only apply to the first.
    const regular = await api.createCart(tag, { session_token: `${tag}-a`, status: 'abandoned' });
    const converted = await api.createCart(tag, { session_token: `${tag}-b`, status: 'abandoned' });
    await api.patch('carts', converted.id, { status: 'converted' });
    expect((await api.get('carts', regular.id)).status).toBe('abandoned');
    expect((await api.get('carts', converted.id)).status).toBe('converted');

    await openList(page, 'carts');
    await searchList(page, tag, 2);
    await page.getByTestId('select-all').check();
    await expect(page.getByTestId('bulk-toolbar')).toContainText('2 selected');
    await page.getByTestId('bulk-action-activate').click();

    const result = page.getByTestId('bulk-result');
    await expect(result).toBeVisible();
    await expect(page.getByTestId('bulk-result-summary')).toHaveText(
      /Activate Carts: applied to 1 of 2 selected; 1 record was not changed\./,
    );
    await expect(page.getByTestId(`bulk-result-item-${converted.id}`)).toContainText(
      "You don't have permission to change this record",
    );
    await expect(page.getByTestId(`bulk-result-item-${regular.id}`)).toHaveCount(0);
    // Only the skipped record stays selected for follow-up.
    await expect(page.getByTestId('bulk-toolbar')).toContainText('1 selected');
    await expect(page.getByTestId(`select-${converted.id}`)).toBeChecked();

    expect((await api.get('carts', regular.id)).status).toBe('active');
    expect((await api.get('carts', converted.id)).status).toBe('converted');

    await page.getByTestId('bulk-result-dismiss').click();
    await expect(result).toHaveCount(0);
  });

  test('reports a fully rejected action without claiming success', async ({ adminPage: page, api, tag }) => {
    const converted = await api.createCart(tag, { session_token: `${tag}-p`, status: 'abandoned' });
    await api.patch('carts', converted.id, { status: 'converted' });

    await openList(page, 'carts');
    await searchList(page, tag, 1);
    await page.getByTestId(`select-${converted.id}`).check();
    await page.getByTestId('bulk-action-activate').click();

    await expect(page.getByTestId(`bulk-result-item-${converted.id}`)).toBeVisible();
    await expect(page.getByText('No permitted objects found for action')).toBeVisible();
    await expect(page.getByText('Success', { exact: true })).toHaveCount(0);
    expect((await api.get('carts', converted.id)).status).toBe('converted');
  });

  test('deletes what it can and names each record it could not delete', async ({ adminPage: page, api, tag }) => {
    const parent = await api.createCategory(tag, { n: '-parent', name: `${tag} Parent` });
    await api.createProduct(tag, parent.id, { n: '-item', name: `${tag} Product` });
    const loose = await api.createCategory(tag, { n: '-loose', name: `${tag} Loose` });

    await openList(page, 'categories');
    await searchList(page, tag, 2);
    await page.getByTestId(`select-${parent.id}`).check();
    await page.getByTestId(`select-${loose.id}`).check();
    await page.getByTestId('bulk-delete-button').click();
    const dialog = page.getByTestId('bulk-delete-dialog');
    await dialog.getByRole('button', { name: 'Delete Selected', exact: true }).click();
    await expect(dialog).toBeHidden();

    await expect(page.getByTestId('bulk-result')).toBeVisible();
    await expect(page.getByTestId('bulk-result-summary')).toHaveText(
      /Delete: applied to 1 of 2 selected; 1 record was not changed\./,
    );
    await expect(page.getByTestId(`bulk-result-item-${parent.id}`)).toContainText(
      'Other records still refer to this record',
    );
    await expect(page.locator('body')).not.toContainText('fk_products_category_id');

    expect(await api.exists('categories', loose.id)).toBe(false);
    expect(await api.exists('categories', parent.id)).toBe(true);
    await expect(page.getByTestId('pagination-status')).toHaveText('Showing 1–1 of 1');
    await expect(page.getByTestId(`select-${loose.id}`)).toHaveCount(0);
    await expect(page.getByTestId(`select-${parent.id}`)).toBeVisible();
  });
});

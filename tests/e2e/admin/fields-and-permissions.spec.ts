import { test, expect, openList, searchList } from './support/fixtures';
import { adminURL } from './support/env';

test.describe('@core read-only and auto-managed fields', () => {
  test('hides them on create and disables them on edit', async ({ adminPage: page, api, tag }) => {
    // created_at/updated_at are auto-managed by the database; level is
    // listed in the Category admin's ReadOnlyFields.
    const meta = await (await api.raw('GET', '/meta/categories')).json();
    const readOnly = Object.fromEntries(meta.fields.map((f: any) => [f.name, f.read_only]));
    expect(readOnly).toMatchObject({ created_at: true, updated_at: true, level: true, name: false });

    await page.goto(adminURL('/categories/create'));
    await expect(page.locator('#name')).toBeEditable();
    for (const name of ['created_at', 'updated_at', 'level']) {
      await expect(page.locator(`#${name}`)).toHaveCount(0);
    }

    const row = await api.createCategory(tag);
    await page.goto(adminURL(`/categories/${row.id}`));
    await expect(page.locator('#name')).toBeEditable();
    for (const name of ['created_at', 'updated_at', 'level']) {
      await expect(page.locator(`#${name}`)).toBeDisabled();
    }
  });

  test('ignores writes to them and keeps the stored values', async ({ api, tag }) => {
    const row = await api.createCategory(tag);
    const before = await api.get('categories', row.id);

    const response = await api.raw('PATCH', `/categories/${row.id}`, {
      level: 9,
      created_at: '2001-01-01T00:00:00Z',
      name: `${tag} renamed`,
    });
    expect(response.status()).toBe(200);

    const after = await api.get('categories', row.id);
    expect(after.name).toBe(`${tag} renamed`);
    expect(after.level).toBe(before.level);
    expect(after.created_at).toBe(before.created_at);
  });

  test('rejects an unknown field with a validation error instead of a server error', async ({ api, tag }) => {
    const response = await api.raw('POST', '/categories', {
      name: `${tag} Unknown`,
      slug: `${tag}-unknown`,
      not_a_field: 1,
    });
    expect(response.status()).toBe(400);
    const body = await response.json();
    expect(body.error.code).toBe('validation_error');
    expect(body.error.details.not_a_field).toEqual(['unknown field']);
    expect((await api.list('categories', { search: tag })).count).toBe(0);
  });
});

test.describe('@core object permissions', () => {
  test('denies editing a protected record and leaves it unchanged', async ({ adminPage: page, api, tag }) => {
    // Cart admin: a converted cart may not be changed in the admin.
    const cart = await api.createCart(tag, { session_token: `${tag}-cart`, status: 'abandoned' });
    await api.patch('carts', cart.id, { status: 'converted' });

    await page.goto(adminURL(`/carts/${cart.id}`));
    await expect(page.locator('#session_token')).toHaveValue(`${tag}-cart`);
    await page.locator('#session_token').fill(`${tag}-hijacked`);
    await page.getByTestId('submit-button').click();

    await expect(page.getByTestId('form-errors')).toContainText("You don't have permission to change this object");
    await expect(page).toHaveURL(new RegExp(`${adminURL(`/carts/${cart.id}`)}$`));

    const stored = await api.get('carts', cart.id);
    expect(stored).toMatchObject({ session_token: `${tag}-cart`, status: 'converted' });
  });

  test('hides delete controls where deletion is not permitted and refuses direct deletes', async ({ adminPage: page, api, tag }) => {
    // Payment admin: payments are immutable records and never deleted.
    const meta = await (await api.raw('GET', '/meta/payments')).json();
    expect(meta.permissions).toMatchObject({ view: true, delete: false });

    const payment = await api.createPayment(tag);

    await openList(page, 'payments');
    await searchList(page, payment.transaction_id, 1);
    await expect(page.getByTestId('bulk-toolbar')).toHaveCount(0);
    await page.getByTestId(`select-${payment.id}`).check();
    await expect(page.getByTestId('bulk-toolbar')).toBeVisible();
    await expect(page.getByTestId('bulk-delete-button')).toHaveCount(0);
    await expect(page.locator('[data-testid^="delete-"]')).toHaveCount(0);

    const response = await api.raw('DELETE', `/payments/${payment.id}`);
    expect(response.status()).toBe(403);
    const bulk = await api.raw('DELETE', '/payments/bulk-delete', { ids: [payment.id] });
    expect(bulk.status()).toBe(403);
  });
});

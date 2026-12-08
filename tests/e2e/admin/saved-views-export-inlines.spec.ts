import fs from 'node:fs/promises';
import { test, expect, openList, searchList, chooseOption } from './support/fixtures';
import { adminURL } from './support/env';

test.describe('admin saved views, export, and inline relations', () => {
  test('creates, persists, applies, and deletes a saved view', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    await api.createCategory(tag, { n: '-1', name: `${tag} Active`, is_active: true });
    await api.createCategory(tag, { n: '-2', name: `${tag} Inactive`, is_active: false });

    await openList(page, 'categories');
    await searchList(page, tag, 2);

    await page.getByTestId('filter-button').click();
    await chooseOption(page, 'filter-is_active', 'Yes');
    await page.getByTestId('close-filters').click();
    await expect(page.getByTestId('pagination-status')).toHaveText(/ of 1$/);

    const viewName = `Active ${tag}`;
    await page.getByTestId('save-view-button').click();
    await expect(page.getByTestId('save-view-dialog')).toBeVisible();
    await page.getByTestId('save-view-name').fill(viewName);
    await page.getByTestId('save-view-confirm').click();
    await expect(page.getByTestId('save-view-dialog')).toHaveCount(0);

    const savedTab = page.getByRole('tab', { name: viewName });
    await expect(savedTab).toBeVisible();

    const tabTestId = await savedTab.getAttribute('data-testid');
    expect(tabTestId).toBeTruthy();
    const viewId = tabTestId!.replace(/^view-tab-/, '');

    // Reload and verify persistence, then apply the saved view
    await openList(page, 'categories');
    await expect(page.getByTestId(`view-tab-${viewId}`)).toBeVisible();
    await page.getByTestId(`view-tab-${viewId}`).click();
    await expect(page.getByTestId(`view-tab-${viewId}`)).toHaveAttribute('aria-selected', 'true');
    await expect(page.getByTestId('pagination-status')).toHaveText(/ of 1$/);
    await expect(page.locator('tbody')).toContainText(`${tag} Active`);

    // Delete the saved view and verify removal
    await page.getByTestId(`view-tab-menu-${viewId}`).click();
    await page.getByTestId(`delete-view-${viewId}`).click();
    await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click();
    await expect(page.getByTestId(`view-tab-${viewId}`)).toHaveCount(0);

    await page.reload();
    await expect(page.getByTestId(`view-tab-${viewId}`)).toHaveCount(0);
  });

  test('exports filtered records as CSV and JSON', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    await api.createCategory(tag, { n: '-1', name: `${tag} Exported`, is_active: true });

    await openList(page, 'categories');
    await searchList(page, tag, 1);

    await page.getByTestId('export-select').click();
    const [csvDownload] = await Promise.all([
      page.waitForEvent('download'),
      page.getByTestId('export-csv').click(),
    ]);
    expect(csvDownload.suggestedFilename()).toMatch(/\.csv$/);
    const csvPath = await csvDownload.path();
    expect(csvPath).toBeTruthy();
    const csvContent = await fs.readFile(csvPath!, 'utf8');
    expect(csvContent).toContain(`${tag} Exported`);

    await page.getByTestId('export-select').click();
    const [jsonDownload] = await Promise.all([
      page.waitForEvent('download'),
      page.getByTestId('export-json').click(),
    ]);
    expect(jsonDownload.suggestedFilename()).toMatch(/\.json$/);
    const jsonPath = await jsonDownload.path();
    expect(jsonPath).toBeTruthy();
    const jsonContent = await fs.readFile(jsonPath!, 'utf8');
    const parsed = JSON.parse(jsonContent);
    expect(JSON.stringify(parsed)).toContain(`${tag} Exported`);
  });

  test('renders inline related rows and supports adding a new inline row', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const parent = await api.createCategory(tag, { n: '-parent', name: `${tag} Parent` });
    await api.createCategory(tag, {
      n: '-child',
      name: `${tag} Child`,
      parent_id: parent.id,
    });

    await page.goto(adminURL(`/categories/${parent.id}`));
    const inlineSection = page.locator('#section-inline-children');
    await expect(inlineSection).toBeVisible();
    await expect(inlineSection).toContainText('Subcategories');
    await expect(inlineSection.locator('input').first()).toHaveValue(`${tag} Child`);

    await inlineSection.getByRole('button', { name: 'Add Subcategories' }).click();
    await expect(inlineSection).toContainText('#2');
  });
});

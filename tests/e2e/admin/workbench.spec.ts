import { test, expect, openList, searchList, chooseOption } from './support/fixtures';
import { adminURL } from './support/env';

test.describe('workbench shell', () => {
  test('opens command palette with Ctrl+K, navigates to a model, and tracks recents', async ({ adminPage: page }) => {
    await page.goto(adminURL('/'));
    await expect(page.getByTestId('nav-categories')).toBeVisible();

    await page.keyboard.press('ControlOrMeta+k');
    const dialog = page.getByRole('dialog', { name: 'Global search' });
    await expect(dialog).toBeVisible();

    const input = page.getByTestId('global-search-input');
    await expect(input).toBeFocused();
    await input.fill('Categories');
    await expect(dialog.getByText('Categories')).toBeVisible();
    await input.press('Enter');

    await expect(page).toHaveURL(new RegExp(`${adminURL('/categories')}$`));
    await expect(dialog).toHaveCount(0);

    await page.keyboard.press('ControlOrMeta+k');
    await expect(dialog).toBeVisible();
    const recentGroup = dialog.locator('[cmdk-group][data-value="Recent"]');
    await expect(recentGroup).toBeVisible();
    await expect(recentGroup).toContainText('Categories');
  });

  test('pins a model in the sidebar and persists across reload', async ({ adminPage: page }) => {
    await page.goto(adminURL('/'));
    const sidebar = page.getByRole('complementary', { name: 'Admin navigation' });
    const navCategories = sidebar.getByTestId('nav-categories');
    await expect(navCategories).toBeVisible();

    await navCategories.hover();
    await sidebar.getByRole('button', { name: 'Pin Categories' }).click();
    await expect(sidebar.getByTestId('sidebar-pinned-group')).toBeVisible();
    await expect(sidebar.getByTestId('nav-pinned-categories')).toBeVisible();

    await page.reload();
    await expect(sidebar.getByTestId('sidebar-pinned-group').getByTestId('nav-pinned-categories')).toBeVisible();
  });

  test('toggles compact density on html and persists across reload', async ({ adminPage: page }) => {
    await page.goto(adminURL('/'));
    await expect(page.locator('html')).not.toHaveAttribute('data-density', 'compact');

    await page.getByTestId('density-toggle').click();
    await expect(page.locator('html')).toHaveAttribute('data-density', 'compact');

    await page.reload();
    await expect(page.locator('html')).toHaveAttribute('data-density', 'compact');
  });

  test('filters sidebar models and clears the filter', async ({ adminPage: page }) => {
    await page.goto(adminURL('/'));
    const sidebar = page.getByRole('complementary', { name: 'Admin navigation' });
    const catalogGroup = sidebar.getByTestId('sidebar-group-catalog');
    await expect(catalogGroup).toBeVisible();
    await expect(sidebar.getByTestId('nav-categories')).toBeVisible();

    await catalogGroup.click();
    await expect(sidebar.getByTestId('nav-categories')).toHaveCount(0);
    await catalogGroup.click();
    await expect(sidebar.getByTestId('nav-categories')).toBeVisible();

    const filterInput = sidebar.getByLabel('Filter models');
    await filterInput.fill('ware');
    await expect(sidebar.getByTestId('nav-warehouses')).toBeVisible();
    await expect(sidebar.getByTestId('nav-categories')).toHaveCount(0);

    await sidebar.getByRole('button', { name: 'Clear model filter' }).click();
    await expect(sidebar.getByTestId('nav-categories')).toBeVisible();
  });
});

test.describe('workbench list', () => {
  test('supports view tabs, filter chips, keyboard navigation, selection, and inspector', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    await api.createCategory(tag, { n: '-1', name: `${tag} Alpha`, is_active: true, sort_order: 1 });
    await api.createCategory(tag, { n: '-2', name: `${tag} Beta`, is_active: true, sort_order: 2 });

    await openList(page, 'categories');

    const allTab = page.getByTestId('view-tab-all');
    await expect(allTab).toBeVisible();
    await expect(allTab).toHaveAttribute('aria-selected', 'true');
    await expect(allTab).toContainText('All');

    await page.getByTestId('filter-button').click();
    await chooseOption(page, 'filter-is_active', 'Yes');
    await page.getByTestId('close-filters').click();
    await expect(page.getByTestId('filter-chips')).toBeVisible();
    await expect(page.getByTestId('filter-chip-is_active')).toContainText('Yes');

    await page.getByTestId('remove-filter-is_active').click();
    await expect(page.getByTestId('filter-chip-is_active')).toHaveCount(0);

    await searchList(page, tag, 2);
    await page.getByTestId('search-input').blur();

    const rows = page.locator('tbody tr');
    await expect(rows).toHaveCount(2);
    const firstId = await rows.nth(0).getAttribute('data-record-id');
    const secondId = await rows.nth(1).getAttribute('data-record-id');
    expect(firstId).toBeTruthy();
    expect(secondId).toBeTruthy();

    // j/k move a roving tabindex and real keyboard focus together.
    await page.keyboard.press('j');
    await expect(rows.nth(0)).toHaveAttribute('tabindex', '0');
    await expect(rows.nth(0)).toBeFocused();
    await page.keyboard.press('j');
    await expect(rows.nth(1)).toHaveAttribute('tabindex', '0');
    await expect(rows.nth(0)).toHaveAttribute('tabindex', '-1');
    await expect(rows.nth(1)).toBeFocused();
    await page.keyboard.press('k');
    await expect(rows.nth(0)).toHaveAttribute('tabindex', '0');
    await expect(rows.nth(0)).toBeFocused();

    await page.keyboard.press('x');
    const bulkToolbar = page.getByTestId('bulk-toolbar');
    await expect(bulkToolbar).toBeVisible();
    await expect(bulkToolbar).toContainText('1 selected');

    await page.keyboard.press('Escape');
    await expect(bulkToolbar).toHaveCount(0);

    await page.keyboard.press('Enter');
    const inspector = page.getByTestId('record-inspector');
    await expect(inspector).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`[?&]open=${firstId}(?:&|$)`));

    await page.keyboard.press('Escape');
    await expect(inspector).toHaveCount(0);
    await expect(page).not.toHaveURL(/[?&]open=/);

    await rows.nth(1).locator('td').nth(2).click();
    await expect(inspector).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`[?&]open=${secondId}(?:&|$)`));

    await page.keyboard.press('Escape');
    await expect(inspector).toHaveCount(0);

    // After a mouse click, moving with k and pressing Enter must open the
    // highlighted row, not the row that was clicked.
    await page.keyboard.press('k');
    await expect(rows.nth(0)).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(inspector).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`[?&]open=${firstId}(?:&|$)`));

    await page.keyboard.press('Escape');
    await expect(inspector).toHaveCount(0);
  });
});

test.describe('workbench record', () => {
  test('shows outline, dirty markers, saves with Ctrl+S, and records old -> new history', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const beforeName = `${tag} Before`;
    const afterName = `${tag} After`;
    const row = await api.createCategory(tag, { name: beforeName, slug: `${tag}-before` });

    await page.goto(adminURL(`/categories/${row.id}`));
    await expect(page.getByRole('navigation', { name: 'Record sections' })).toBeVisible();
    await expect(page.getByTestId('tab-overview')).toBeVisible();
    await expect(page.getByTestId('tab-history')).toBeVisible();

    await page.locator('#name').fill(afterName);
    await expect(page.getByTestId('edited-tag-name')).toHaveText('Edited');
    await expect(page.getByTestId('record-save-bar')).toBeVisible();
    await expect(page.getByTestId('record-save-bar')).toContainText('1 unsaved change');

    await page.keyboard.press('ControlOrMeta+s');
    await expect(page.getByText('Category updated successfully')).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`${adminURL('/categories')}$`));
    expect((await api.get('categories', row.id)).name).toBe(afterName);

    await page.goto(adminURL(`/categories/${row.id}`));
    const historySection = page.locator('#section-history');
    await expect(historySection).toBeVisible();
    await expect(historySection).toContainText(beforeName);
    await expect(historySection).toContainText('→');
    await expect(historySection).toContainText(afterName);
  });
});

test.describe('workbench activity', () => {
  test('lists recorded changes with old/new values and filters by model', async ({
    adminPage: page,
    api,
    tag,
  }) => {
    const beforeName = `${tag} ActBefore`;
    const afterName = `${tag} ActAfter`;
    const row = await api.createCategory(tag, { name: beforeName, slug: `${tag}-act` });
    await api.patch('categories', row.id, { name: afterName });

    await page.goto(adminURL('/activity'));
    const entry = page.locator('li', { hasText: afterName }).first();
    await expect(entry).toBeVisible();
    await expect(entry).toContainText(beforeName);
    await expect(entry).toContainText(afterName);

    const modelFilter = page.getByTestId('activity-model-filter');
    await modelFilter.click();
    await page.getByRole('option', { name: 'Warehouses' }).click();
    await expect(page).toHaveURL(/[?&]model=warehouses/);
    await expect(page.locator('li', { hasText: afterName })).toHaveCount(0);

    await modelFilter.click();
    await page.getByRole('option', { name: 'Categories' }).click();
    await expect(page).toHaveURL(/[?&]model=categories/);
    await expect(page.locator('li', { hasText: afterName }).first()).toBeVisible();
  });
});

test.describe('workbench schema', () => {
  test('renders Fields and Your permissions panels and filters the model list', async ({ adminPage: page }) => {
    await page.goto(adminURL('/registry?model=categories'));

    await expect(page.getByRole('heading', { level: 1, name: 'Category' })).toBeVisible();
    const fieldsPanel = page.getByTestId('schema-fields-panel');
    await expect(fieldsPanel).toBeVisible();
    await expect(fieldsPanel).toContainText('name');

    const permissionsPanel = page.getByRole('region', { name: 'Your permissions' });
    await expect(permissionsPanel).toBeVisible();
    await expect(permissionsPanel).toContainText('view');

    const modelNav = page.getByRole('navigation', { name: 'Models' });
    await modelNav.getByLabel('Filter models').fill('ware');
    await expect(modelNav.getByRole('button', { name: /Warehouses/i })).toBeVisible();
    await expect(modelNav.getByRole('button', { name: /Categories/i })).toHaveCount(0);
  });
});

test.describe('workbench dashboard', () => {
  test('renders heading and at least one Recent activity entry', async ({ adminPage: page, api, tag }) => {
    const row = await api.createCategory(tag, { name: `${tag} Dash` });
    await api.patch('categories', row.id, { name: `${tag} Dash Updated` });

    await page.goto(adminURL('/'));
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    const activityPanel = page.getByRole('region', { name: 'Recent activity' });
    await expect(activityPanel).toBeVisible();
    await expect(activityPanel.locator('ul:not([aria-label]) > li').first()).toBeVisible();
  });
});

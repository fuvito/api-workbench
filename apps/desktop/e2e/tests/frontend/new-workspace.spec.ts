import { test, expect, gotoApp } from '../../fixtures/test.js'

test('a workspace is made from a name and a location, and its description can be read and changed', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 760 })
  await gotoApp(page)
  await page.getByRole('menuitem', { name: 'File', exact: true }).click()
  await page.getByText('New Workspace…').click()
  const dialog = page.getByRole('dialog', { name: 'New workspace' })
  await expect(dialog.getByLabel('Location')).toHaveValue('/home/me')
  await dialog.getByLabel('Name').fill('shop-api')
  await expect(dialog.getByTestId('ws-folder')).toHaveText('Will be created: /home/me/shop-api')
  await dialog.getByLabel('Description (optional)').fill('Orders and payments')
  await page.screenshot({ path: 'test-results/new-workspace.png' })
  await dialog.getByRole('button', { name: 'Create' }).click()
  await expect(dialog).toBeHidden()

  await page.getByRole('button', { name: 'Workspace', exact: true }).click()
  const card = page.getByRole('region', { name: 'Description' })
  await expect(card).toContainText('Orders and payments')
  await card.getByRole('button', { name: 'Edit the description' }).click()
  await card.getByLabel('Description of the workspace').fill('Changed')
  await card.getByRole('button', { name: 'Save' }).click()
  await expect(card).toContainText('Changed')
})

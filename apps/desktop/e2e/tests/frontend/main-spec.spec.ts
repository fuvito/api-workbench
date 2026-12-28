import { test, expect, gotoApp, openTool } from '../../fixtures/test.js'

test('the main spec set on the Workspace page is where the other pages start', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('button', { name: 'Workspace', exact: true }).click()
  const card = page.getByRole('region', { name: 'Main spec' })
  await card.getByRole('button', { name: 'Set' }).click()
  await card.getByLabel('Choose the main spec').selectOption('/workspace/specs/shop.yaml')
  await card.getByRole('button', { name: 'Save' }).click()
  await expect(card).toContainText('specs/shop.yaml')
  await page.screenshot({ path: 'test-results/main-spec.png' })

  await page.getByRole('button', { name: 'Conformance', exact: true }).click()
  await expect(page.locator('#conf-spec')).toHaveValue('/workspace/specs/shop.yaml')
  await openTool(page, 'Spec Report')
  await expect(page.getByTestId('spec-report-page').getByLabel('Spec in this workspace')).toHaveValue('/workspace/specs/shop.yaml')
})

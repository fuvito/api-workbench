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

test('a main spec at an address is still there after trying another choice', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('button', { name: 'Workspace', exact: true }).click()
  const card = page.getByRole('region', { name: 'Main spec' })
  await card.getByRole('button', { name: 'Set' }).click()
  await card.getByLabel('Choose the main spec').selectOption('address:')
  await card.getByLabel('Web address of the main spec').fill('https://example.com/openapi.yaml')
  await card.getByRole('button', { name: 'Save' }).click()

  await page.getByRole('button', { name: 'Conformance', exact: true }).click()
  const box = page.getByLabel('Web address of the spec')
  await expect(box).toHaveValue('https://example.com/openapi.yaml')
  await page.locator('#conf-spec').selectOption('')
  await page.locator('#conf-spec').selectOption('address:')
  await expect(box).toHaveValue('https://example.com/openapi.yaml')
})

test('a spec file the list does not have can be chosen', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('button', { name: 'Conformance', exact: true }).click()
  await page.getByRole('button', { name: 'Choose file…' }).click()
  await expect(page.locator('#conf-spec')).toHaveValue('/elsewhere/big.json')
})

test('the CLI Command Builder starts with the main spec and can show it', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('button', { name: 'Workspace', exact: true }).click()
  const card = page.getByRole('region', { name: 'Main spec' })
  await card.getByRole('button', { name: 'Set' }).click()
  await card.getByLabel('Choose the main spec').selectOption('address:')
  await card.getByLabel('Web address of the main spec').fill('https://example.com/openapi.yaml')
  await card.getByRole('button', { name: 'Save' }).click()

  await openTool(page, 'CLI Command Builder')
  await page.getByRole('button', { name: /clrsig conform/ }).first().click()
  await expect(page.locator('#cli-spec')).toHaveValue('https://example.com/openapi.yaml')
  await page.getByRole('button', { name: 'View spec' }).click()
  await expect(page.getByTestId('spec-panel')).toContainText('openapi: 3.0.3')
})

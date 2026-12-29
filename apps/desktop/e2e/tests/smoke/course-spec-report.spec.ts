import { test } from '@playwright/test'
import { shot, openWs } from './course-helpers'

test.use({ actionTimeout: 15_000 })
const WS = 'C:/temp/course-ws'
test('spec report', async ({ page }) => {
  await openWs(page, WS)
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Spec Report' }).click()
  await page.waitForTimeout(800)
  await page.getByRole('main').getByRole('combobox', { name: 'Spec in this workspace' }).selectOption('clrsig/fixtures/refused-spec-two-faults.yaml')
  await page.getByRole('main').getByRole('button', { name: 'Show report' }).click()
  await page.waitForTimeout(2500)
  await shot(page, 'spec-report')
})

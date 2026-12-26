import { test } from '@playwright/test'
import { shot, openWs } from './course-helpers'

test.use({ actionTimeout: 15_000 })
const WS = 'C:/temp/course-ws'
test('spec report', async ({ page }) => {
  await openWs(page, WS)
  await page.getByRole('button', { name: /^Tools/ }).click()
  await page.getByRole('menuitem', { name: 'Spec Report' }).click()
  await page.waitForTimeout(800)
  await page.getByRole('complementary').getByRole('button', { name: /refused-spec-two-faults/ }).click()
  await page.waitForTimeout(800)
  const show = page.getByRole('main').getByRole('button', { name: 'Show report' })
  if (await show.count()) await show.click()
  await page.waitForTimeout(2500)
  await shot(page, 'spec-report')
})

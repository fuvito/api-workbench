import { test as base, expect, type Page } from '@playwright/test'
import { setupMockBridge } from './mockBridge.js'

export { expect }

/** Extended test that injects the mock bridge before every navigation. */
export const test = base.extend<{ page: Page }>({
  page: async ({ page }, use) => {
    await page.addInitScript(setupMockBridge)
    await use(page)
  },
})

/** Navigate to the app root and wait for the URL input to appear. */
export async function gotoApp(page: Page) {
  await page.goto('/')
  await page.getByPlaceholder('https://api.example.com/endpoint').waitFor({ timeout: 10_000 })
}

/**
 * Open Spec Report, Agent Interoperability or the CLI Command Builder from the left bar: from the bar
 * itself when it is there, otherwise from the More menu.
 */
export async function openTool(page: Page, name: 'Spec Report' | 'Agent Interoperability' | 'CLI Command Builder') {
  const onBar = page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name })
  if (name !== 'CLI Command Builder') { await onBar.click(); return }
  await page.getByRole('button', { name: /^More pages/ }).click()
  await page.getByRole('menuitem', { name }).click()
}

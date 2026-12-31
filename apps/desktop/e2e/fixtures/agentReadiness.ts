import type { Page } from '@playwright/test'
import { openTool } from './test.js'

/** Opens the Agent Readiness page with a report on specs/shop.yaml, for the pictures in the documents. */
export async function showAgentReadiness(page: Page) {
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /Agent readiness/ }).click()
  const report = page.getByTestId('agent-readiness-page')
  await report.getByRole('combobox').selectOption({ label: 'specs/shop.yaml' })
  await report.getByRole('button', { name: 'Check readiness' }).click()
  await report.getByText('Operation without a summary').click()
}

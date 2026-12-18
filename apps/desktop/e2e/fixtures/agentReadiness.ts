import type { Page } from '@playwright/test'

/** Opens the Agent Readiness page with a report on specs/shop.yaml, for the pictures in the documents. */
export async function showAgentReadiness(page: Page) {
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Agent Readiness', exact: true }).click()
  const report = page.getByTestId('agent-readiness-page')
  await report.getByRole('combobox').selectOption({ label: 'specs/shop.yaml' })
  await report.getByRole('button', { name: 'Check readiness' }).click()
  await report.getByText('Operation without a summary').click()
}

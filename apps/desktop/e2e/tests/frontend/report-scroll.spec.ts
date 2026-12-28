import { test, expect, gotoApp } from '../../fixtures/test.js'
import { showAgentReadiness } from '../../fixtures/agentReadiness.js'
import { showSpecReport } from '../../fixtures/specReport.js'

for (const [name, testid, show] of [
  ['Agent Readiness', 'agent-readiness', showAgentReadiness],
  ['Spec Report', 'spec-report', showSpecReport],
] as const) {
  test(`${name}: a result taller than the window can be scrolled to its end`, async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 420 })
    await gotoApp(page)
    await show(page)
    const result = page.getByTestId(`${testid}-result`)
    // nothing is cut off inside the box, and the page scrolls to the box's last line
    expect(await result.evaluate(el => el.scrollHeight - el.clientHeight)).toBeLessThanOrEqual(1)
    await result.evaluate(el => { el.parentElement!.scrollTop = el.parentElement!.scrollHeight })
    await expect(result.locator(':scope > :last-child > :last-child')).toBeInViewport()
  })
}
